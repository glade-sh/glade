package apextest

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Layers are in deployment order. The final layer owns the native rows.
type processBuilderProbe struct {
	registeredProcesses bool
	layers              []string
	class               string
	named               []string
}

type processBuilderRow struct{ api, route, method string }

func (p processBuilderProbe) check(t *testing.T, routes ...string) {
	t.Helper()
	root := t.TempDir()
	var fixture string
	for _, layer := range p.layers {
		fixture = filepath.Join("testdata", "conformance", "process_builder_"+layer)
		copyTreePlain(t, filepath.Join(fixture, "project"), root)
	}
	native := map[processBuilderRow]string{}
	lines := strings.Split(strings.TrimRight(processBuilderSource(t, filepath.Join(fixture, "org.tsv")), "\n"), "\n")
	if lines[0] != "api\troute\tcase\tactual" {
		t.Fatal("unexpected native header", lines[0])
	}
	for _, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 || fields[3] == "" {
			t.Fatalf("malformed native row %q", line)
		}
		key := processBuilderRow{fields[0], fields[1], fields[2]}
		if _, ok := native[key]; ok {
			t.Fatalf("duplicate native row %v", key)
		}
		native[key] = fields[3]
	}
	anon := p.named
	var waitSource string
	if p.class == "CedarPb" {
		anon = []string{"anonymous"}
		waitSource = processBuilderSource(t, filepath.Join(fixture, "anonymous.apex"))
	}
	const floor, ceiling = 50, 68
	if want := (ceiling - floor + 1) * (len(p.named) + len(anon)); len(native) != want {
		t.Fatalf("got %d native rows, want %d", len(native), want)
	}
	for version := floor; version <= ceiling; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			if p.registeredProcesses && version != 62 && version != 67 {
				manifest := filepath.Join(root, "sfdx-project.json")
				historical := processBuilderSource(t, manifest)
				copyTreePlain(t, filepath.Join(fixture, "recaptured-project"), root)
				t.Cleanup(func() { writeFile(t, manifest, historical) })
			}
			class := p.install(t, root, api)
			index := loadTestIndex(t, root)
			snapshot, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if p.registeredProcesses {
				checkCapturedProcessRegistration(t, fixture, api, snapshot)
			}
			for _, route := range routes {
				cases := p.named
				if route == "anonymous" {
					cases = anon
				}
				for _, name := range cases {
					if _, ok := native[processBuilderRow{api, route, name}]; !ok {
						t.Fatalf("missing native %s/%s/%s", api, route, name)
					}
				}
				if route == "istest" {
					p.checkNamed(t, &snapshot, index, class, api, native)
				} else {
					p.checkAnonymous(t, snapshot, index, class, api, native, cases, waitSource)
				}
			}
		})
	}
}

func processBuilderSource(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Rebuild the current version's class and test from the original API 62
// fixture. The literal api= text and the wait control's unique tag are part
// of the native probe. All other components retain their original versions,
// except the custom metadata trigger, which was versioned with its caller.
func (p processBuilderProbe) install(t *testing.T, root, api string) string {
	t.Helper()
	version := strings.TrimSuffix(api, ".0")
	prefix := p.class + version
	dir := filepath.Join(root, "force-app", "main", "default")
	if p.class == "FernMetadata" {
		path := filepath.Join(dir, "triggers", "FernMetadataTrigger.trigger-meta.xml")
		source := processBuilderSource(t, path)
		writeFile(t, path, strings.Replace(source, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1))
		t.Cleanup(func() { writeFile(t, path, source) })
	}
	if version == "62" || version == "67" {
		return prefix
	}
	// The new captures shared a Developer org with Person Accounts enabled.
	// Restore the original project shape before replaying a historical row.
	config := filepath.Join(root, "config", "project-scratch-def.json")
	original, err := os.ReadFile(config)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	const scratchDefinition = "testdata/conformance/process_builder_review_personprior/project/config/project-scratch-def.json"
	writeFile(t, config, processBuilderSource(t, scratchDefinition))
	t.Cleanup(func() {
		if original != nil {
			writeFile(t, config, string(original))
		} else if err := os.Remove(config); err != nil {
			t.Error(err)
		}
	})
	from := p.class + "62"
	replacer := strings.NewReplacer(from, prefix, "62.0", api, "'w62'", "'w"+version+"'")
	for _, suffix := range []string{".cls", ".cls-meta.xml", "Test.cls", "Test.cls-meta.xml"} {
		path := filepath.Join(dir, "classes", prefix+suffix)
		writeFile(t, path, replacer.Replace(processBuilderSource(t, filepath.Join(dir, "classes", from+suffix))))
		t.Cleanup(func() {
			if err := os.Remove(path); err != nil {
				t.Error(err)
			}
		})
	}
	return prefix
}

const processBuilderSentinel = "Assertion Failed: Expected: SENTINEL, Actual: "

func processBuilderObserved(typ, message string) string {
	if typ == "System.AssertException" {
		if value, ok := strings.CutPrefix(message, processBuilderSentinel); ok {
			return value
		}
	}
	return typ + ": " + message
}

func (p processBuilderProbe) checkNamed(t *testing.T, snapshot *project.Project, index typesys.Index, class, api string, native map[processBuilderRow]string) {
	t.Helper()
	opts := Options{ProjectSnapshot: snapshot, SelectedClasses: []string{class + "Test"}, NoDiskCache: true, Parallelism: 1}
	if len(p.named) == 1 {
		opts.SelectedMethod = p.named[0]
	}
	run := Run(index, opts)
	seen := map[string]bool{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			method := c.MethodName
			if c.ClassName != class+"Test" || !slices.Contains(p.named, method) || seen[method] {
				t.Fatalf("unexpected named case %s.%s", c.ClassName, method)
			}
			seen[method] = true
			t.Run("istest/"+method, func(t *testing.T) {
				want := native[processBuilderRow{api, "istest", method}]
				if strings.HasPrefix(want, "Deploy error: ") {
					if c.Status != testreport.StatusCompileError || c.Problem == nil {
						t.Fatalf("expected a compile error before running %s, got %+v", method, c)
					}
					if got := processBuilderDeployError(run); got != want {
						t.Errorf("got %s\nwant %s", got, want)
					}
					return
				}
				if c.Status != testreport.StatusFail || c.Problem == nil {
					t.Fatalf("want native exception; got %+v", c)
				}
				got := processBuilderObserved(c.Problem.Type, c.Problem.Message)
				// Salesforce cuts long synchronous assertion messages. The
				// independent anonymous observation pins the complete value.
				full := native[processBuilderRow{api, "anonymous", method}]
				if got != want && !(p.layers[0] == "shapes" && len(p.layers) == 1 && full != want && strings.HasPrefix(full, want) && strings.HasPrefix(got, want)) {
					t.Errorf("got %s\nwant %s", got, want)
				}
				if p.layers[0] == "shapes" && len(p.layers) == 1 && method == "asg" && (api == "62.0" || api == "67.0") {
					t.Run("warm", func(t *testing.T) { replayCapturedAfterSaveWarm(t, index, class+"Test", method, want) })
				}
			})
		}
	}
	if len(seen) != len(p.named) {
		t.Fatalf("ran %d named cases, want %d: %+v", len(seen), len(p.named), run.Summary())
	}
}

// Native deploy captures list the failed components and their individual
// problems. The runner also reports callers excluded by a failed dependency.
func processBuilderDeployError(run testreport.Run) string {
	var failures []string
	flatten := strings.NewReplacer("\r", " ", "\n", " ", "\t", " ")
	for _, exclusion := range run.ExcludedClasses {
		if exclusion.DependsOn != "" {
			continue
		}
		if len(exclusion.Problems) == 0 {
			failures = append(failures, exclusion.ClassName+" "+flatten.Replace(exclusion.Message))
			continue
		}
		for _, problem := range exclusion.Problems {
			failures = append(failures, exclusion.ClassName+" "+flatten.Replace(problem.Message))
		}
	}
	slices.Sort(failures)
	return "Deploy error: " + strings.Join(slices.Compact(failures), " | ")
}

func (p processBuilderProbe) checkAnonymous(t *testing.T, loaded project.Project, index typesys.Index, class, api string, native map[processBuilderRow]string, cases []string, waitSource string) {
	t.Helper()
	sources := newSourceCache()
	sources.seedProjectSnapshot(&loaded)
	org := orgFromIndex(index, sources)
	if err := applyConfiguredTestPermissions(&org, loaded); err != nil {
		t.Fatal(err)
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	triggers, problems := compileProjectTriggers(index)
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	errorID := regexp.MustCompile("Error ID: [0-9]+")
	for _, name := range cases {
		t.Run("anonymous/"+name, func(t *testing.T) {
			source := "System.debug('FERNROW' + " + class + "." + name + "());"
			if waitSource != "" {
				source = waitSource
			}
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			var got string
			if err != nil {
				var fault *vm.RuntimeError
				if !errors.As(err, &fault) {
					t.Fatal(err)
				}
				got = processBuilderObserved(fault.Type, fault.ExceptionMessage())
			} else {
				if waitSource != "" {
					t.Fatal("wait probe returned without its sentinel exception")
				}
				matches := 0
				for _, debug := range result.Debug {
					if v, ok := strings.CutPrefix(debug, "FERNROW"); ok {
						got = v
						matches++
					}
				}
				if matches != 1 {
					t.Fatalf("got %d FERNROW observations", matches)
				}
			}
			got = errorID.ReplaceAllString(got, "Error ID: X")
			if want := native[processBuilderRow{api, "anonymous", name}]; got != want {
				t.Errorf("got %s\nwant %s", got, want)
			}
		})
	}
}

// Check the replay manifest against the deployment order recorded in the native trace.
func checkCapturedProcessRegistration(t *testing.T, fixture, api string, snapshot project.Project) {
	t.Helper()
	facts := processBuilderSource(t, filepath.Join(fixture, "RUN-FACTS.txt"))
	found := false
	for _, line := range strings.Split(facts, "\n") {
		fields := strings.Split(line, "\t")
		if fields[0] != "process-registration-order" {
			continue
		}
		if len(fields) != 3 {
			t.Fatalf("malformed registration order: %q", line)
		}
		if !slices.Contains(strings.Split(fields[1], ","), api) {
			continue
		}
		if found {
			t.Fatalf("duplicate registration for API %s", api)
		}
		found = true
		if fields[2] == "project-default" {
			continue
		}
		names := strings.Split(fields[2], ",")
		var loaded []string
		for _, pkg := range snapshot.PackageDirectories {
			for _, path := range snapshot.FlowFiles {
				name := strings.TrimSuffix(filepath.Base(path), ".flow-meta.xml")
				if snapshot.PackagePathForFile(path) == pkg.Path && slices.Contains(names, name) {
					loaded = append(loaded, name)
				}
			}
		}
		if !slices.Equal(loaded, names) {
			t.Fatalf("manifest deploys %v, native trace recorded %v", loaded, names)
		}
	}
	if !found {
		t.Fatalf("missing native registration for API %s", api)
	}
}

// Both deployment orders are recorded in process_builder_review_reverse/org.tsv.
func TestRuntimeMetadataKeyDistinguishesFlowRegistrationOrder(t *testing.T) {
	fixture := "testdata/conformance/process_builder_review_reverse"
	root := t.TempDir()
	copyTreePlain(t, filepath.Join(fixture, "project"), root)
	var initialPaths []string
	initialBodies := make(map[string][]byte)
	var historicalSources *sourceCache
	check := func(want []string) runtimeCacheKey {
		t.Helper()
		snapshot, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(snapshot.FlowFiles) != 2 {
			t.Fatalf("expected two flows, got %v", snapshot.FlowFiles)
		}
		if initialPaths != nil && !slices.Equal(initialPaths, snapshot.FlowFiles) {
			t.Fatalf("catalog paths changed from %v to %v", initialPaths, snapshot.FlowFiles)
		}
		initialPaths = slices.Clone(snapshot.FlowFiles)
		for _, path := range snapshot.FlowFiles {
			body, err := snapshot.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if initial, ok := initialBodies[path]; ok && !bytes.Equal(body, initial) {
				t.Fatalf("Flow bytes changed for %s", path)
			}
			initialBodies[path] = body
		}
		sources := newSourceCache()
		sources.seedProjectSnapshot(&snapshot)
		key, runtime, err := runtimeFromIndexWithSourceDigests(loadTestIndex(t, root), nil, sources, false)
		if historicalSources == nil {
			historicalSources = sources
		}
		if err != nil || runtime.BaseErr != nil || !runtime.restored.Valid() {
			t.Fatalf("failed to build project runtime: %v, %v", err, runtime.BaseErr)
		}
		org := runtime.restored.CloneOrg()
		engine := dml.NewEngine(&org)
		var got []string
		engine.AutomationTracer = func(event string, args map[string]any) {
			if event == "apex.flow.rule" {
				got = append(got, args["flow"].(string))
			}
		}
		results := engine.Insert([]storage.Record{{Object: "Fern_Mpr__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue("Registration"), "Stage__c": storage.StringValue("go"),
		}}})
		if len(results) != 1 || !results[0].Success {
			t.Fatalf("insert = %#v", results)
		}
		if !slices.Equal(got, want) {
			t.Errorf("dispatched %v, want %v", got, want)
		}
		return key
	}
	readerFirst := check([]string{"Fern_Mpr_A", "Fern_Mpr_Z"})
	manifest := processBuilderSource(t, filepath.Join(fixture, "recaptured-project", "sfdx-project.json"))
	writeFile(t, filepath.Join(root, "sfdx-project.json"), manifest)
	if err := historicalSources.validateCapturedSourceGenerationRaw(); err == nil || !strings.Contains(err.Error(), "sfdx-project.json") {
		t.Errorf("expected the rewritten manifest to invalidate the captured generation, got %v", err)
	}
	writerFirst := check([]string{"Fern_Mpr_Z", "Fern_Mpr_A"})
	if readerFirst == writerFirst {
		t.Fatal("different process registrations share a runtime generation")
	}
}

// The recaptures use a different org shape even where the expected rows
// agree. Keep their complete matrices alongside the rolling route tests.
func TestProcessBuilderAPIMatrixRecaptures(t *testing.T) {
	for _, probe := range []processBuilderProbe{
		{
			layers: []string{"shapes"},
			class:  "FernCases",
			named:  []string{"asg", "asn", "asu", "asubulk", "bmp", "cgl", "chg", "created", "eml", "err", "errups", "evalbulk", "evalnext", "fan", "fanmulti", "flow2", "flow2fail", "flowact", "grp", "mergep", "met", "ord", "ordbulk", "ordsaves", "pri", "rec", "rel", "seq", "sib", "sibmerge", "thr", "thrbulk", "tpl", "two", "twoorder", "upd"},
		},
		{
			layers: []string{"shapes", "review", "review_format"},
			class:  "FernCases",
			named:  []string{"formatformula"},
		},
		{
			layers: []string{"shapes", "review", "review_fourreverse"},
			class:  "FernCases",
			named:  []string{"fourflows"},
		},
		{
			layers: []string{"shapes", "review", "review_lookup", "review_html"},
			class:  "FernCases",
			named:  []string{"lookuphtml"},
		},
		{
			layers: []string{"shapes", "review", "review_lookup"},
			class:  "FernCases",
			named:  []string{"lookupflow"},
		},
		{
			layers: []string{"review_metadata"},
			class:  "FernMetadata",
			named:  []string{"observe"},
		},
		{
			layers: []string{"shapes", "review", "review_mixed"},
			class:  "FernCases",
			named:  []string{"userlookupmixed"},
		},
		{
			layers: []string{"shapes", "review", "review_record", "review_prior", "review_personprior"},
			class:  "FernCases",
			named:  []string{"personprior"},
		},
		{
			layers: []string{"shapes", "review", "review_record", "review_phone"},
			class:  "FernCases",
			named:  []string{"phoneflow"},
		},
		{
			layers: []string{"shapes", "review", "review_picklist"},
			class:  "FernCases",
			named:  []string{"routedpick"},
		},
		{
			layers: []string{"shapes", "review", "review_record", "review_prior"},
			class:  "FernCases",
			named:  []string{"priorformula"},
		},
		{
			layers: []string{"shapes", "review", "review_record"},
			class:  "FernCases",
			named:  []string{"recordflow"},
		},
		{
			layers: []string{"shapes", "review", "review_mixed", "review_wrapped", "review_usersingle"},
			class:  "FernCases",
			named:  []string{"userwrapped"},
		},
		{
			layers: []string{"shapes", "review", "review_mixed", "review_wrapped"},
			class:  "FernCases",
			named:  []string{"userwrapped"},
		},
	} {
		t.Run(probe.layers[len(probe.layers)-1], func(t *testing.T) {
			probe.check(t, "istest", "anonymous")
		})
	}
}
