package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// Replays the separately captured cohort and shared-target cases.
func TestProcessBuilderReviewReverseAnonymousNativeConformance(t *testing.T) {
	t.Run("recapture", func(t *testing.T) { probeReviewReverse.check(t, "anonymous") })
	const fixture = "testdata/conformance/process_builder_review_reverse"
	rows, err := os.ReadFile(filepath.Join(fixture, "rolling-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/conformance/process_builder_shapes/project")); err != nil {
		t.Fatal(err)
	}
	for _, overlay := range []string{filepath.Join("testdata/conformance/process_builder_review", "project"), filepath.Join(fixture, "project")} {
		err = filepath.WalkDir(overlay, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(overlay, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(root, rel), data, 0644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	stageRollingReverseProcesses(t, root)
	writeProcessBuilderCaptureClassesForRows(t, root, "FernCases", rows)
	index := loadTestIndex(t, root)
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	errorID := regexp.MustCompile(`Error ID: [0-9]+`)
	seen := 0
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("malformed row %q", line)
		}
		api, route, name, want := fields[0], fields[1], fields[2], fields[3]
		if route != "anonymous" {
			continue
		}
		seen++
		t.Run(api+"/"+name, func(t *testing.T) {
			index := processBuilderCaptureIndexForVersion(index, "FernCases", api)
			org := orgFromIndex(index)
			if err := applyConfiguredTestPermissions(&org, loaded); err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			triggers, triggerErrors := compileProjectTriggers(index)
			if len(triggerErrors) > 0 {
				t.Fatal(triggerErrors)
			}
			for _, trigger := range triggers {
				if err := runner.base.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			class := "FernCases" + strings.TrimSuffix(api, ".0")
			program, err := vm.CompileAnonymousWithOptions("System.debug('FERNROW' + "+class+"."+name+"());", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			for _, debug := range result.Debug {
				if observed, found := strings.CutPrefix(debug, "FERNROW"); found {
					got = observed
				}
			}
			if got = errorID.ReplaceAllString(got, "Error ID: X"); got != want {
				t.Errorf("\n got  %s\n want %s", got, want)
			}
		})
	}
	if seen == 0 {
		t.Fatal("no anonymous rows")
	}
}

// Named tests replay the same source and rows through the project test runner.
func TestProcessBuilderReviewReverseNamedNativeConformance(t *testing.T) {
	t.Run("recapture", func(t *testing.T) { probeReviewReverse.check(t, "istest") })
	const fixture = "testdata/conformance/process_builder_review_reverse"
	rows, err := os.ReadFile(filepath.Join(fixture, "rolling-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/conformance/process_builder_shapes/project")); err != nil {
		t.Fatal(err)
	}
	for _, overlay := range []string{filepath.Join("testdata/conformance/process_builder_review", "project"), filepath.Join(fixture, "project")} {
		err = filepath.WalkDir(overlay, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(overlay, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(root, rel), data, 0644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	stageRollingReverseProcesses(t, root)
	writeProcessBuilderCaptureClassesForRows(t, root, "FernCases", rows)
	index := loadTestIndex(t, root)
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("bad row %q", line)
		}
		api, route, name, want := fields[0], fields[1], fields[2], fields[3]
		if route != "istest" {
			continue
		}
		count++
		t.Run(api+"/"+name, func(t *testing.T) {
			index := processBuilderCaptureIndexForVersion(index, "FernCases", api)
			class := "FernCases" + strings.TrimSuffix(api, ".0") + "Test"
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: name, NoDiskCache: true, Parallelism: 1})
			n := 0
			const marker = "Expected: SENTINEL, Actual: "
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					n++
					if c.Problem == nil || !strings.Contains(c.Problem.Message, marker) {
						t.Errorf("missing sentinel: %+v", c.Problem)
						continue
					}
					got := strings.TrimSpace(strings.SplitN(c.Problem.Message, marker, 2)[1])
					if got != want {
						t.Errorf("got %s; want %s", got, want)
					}
				}
			}
			if n != 1 {
				t.Fatalf("ran %d cases", n)
			}

		})
	}
	if count != 19 {
		t.Fatalf("got %d rows", count)
	}
}

var probeReviewReverse = processBuilderProbe{
	registeredProcesses: true,
	layers:              []string{"shapes", "review", "review_reverse"},
	class:               "FernCases",
	named:               []string{"multiprocess"},
}

func stageRollingReverseProcesses(t *testing.T, root string) {
	t.Helper()
	manifest := filepath.Join("testdata/conformance/process_builder_shapes/project", "sfdx-project.json")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), processBuilderSource(t, manifest))
	flow := filepath.Join("main", "default", "flows", "Fern_Mpr_Z.flow-meta.xml")
	if err := os.Rename(filepath.Join(root, "writer", flow), filepath.Join(root, "force-app", flow)); err != nil {
		t.Fatal(err)
	}
}

// The API 67 and 68 named rows in process_builder_review_reverse/org.tsv
// capture opposite registration orders for the same process metadata.
func TestProcessBuilderWarmRunAfterPackageDirsChange(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_review_reverse"
	const method = "multiprocess"
	rows := processBuilderSource(t, filepath.Join(fixture, "org.tsv"))
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			for _, layer := range probeReviewReverse.layers {
				copyTreePlain(t, filepath.Join("testdata", "conformance", "process_builder_"+layer, "project"), root)
			}
			copyTreePlain(t, filepath.Join(fixture, "recaptured-project"), root)
			page := filepath.Join(root, "force-app", "main", "default", "pages", "Home.page")
			writeFile(t, page, `<apex:page/>`)
			class := probeReviewReverse.install(t, root, api)
			cfg := filepath.Join(root, "glade.yml")
			original := processBuilderSource(t, cfg)
			override := original + "\nproject:\n  packageDirs: [force-app, writer]\n"
			if api == "68.0" {
				writeFile(t, cfg, override)
			}
			index := loadTestIndex(t, root)
			snapshot, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			opts := Options{SelectedClasses: []string{class + "Test"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1, PerfCounters: true}
			t.Cleanup(ResetPerfCounters)
			observe := func(run testreport.Run) string {
				t.Helper()
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test, got %+v", run.Summary())
				}
				testCase := run.Suites[0].Cases[0]
				if testCase.Problem == nil || testCase.Problem.Type != "System.AssertException" {
					t.Fatalf("missing probe assertion: %+v", testCase.Problem)
				}
				return processBuilderObserved(testCase.Problem.Type, testCase.Problem.Message)
			}
			before := observe(Run(index, opts))
			ResetPerfCounters()
			if warm := observe(Run(index, opts)); warm != before || SnapshotPerfCounters().Phases.MemoryCacheHits == 0 {
				t.Fatal("unchanged rerun did not reuse the seeded runtime")
			}
			if api == "67.0" {
				writeFile(t, cfg, override)
			} else {
				writeFile(t, cfg, original)
			}
			var want string
			for _, line := range strings.Split(rows, "\n") {
				if actual, ok := strings.CutPrefix(line, api+"\tistest\t"+method+"\t"); ok {
					want = actual
					break
				}
			}
			if want == "" || before == want {
				t.Fatal("expected the selected native row to distinguish the two orders")
			}
			if got := observe(Run(loadTestIndex(t, root), opts)); got != want {
				t.Errorf("after changing packageDirs, got %s\nwant %s", got, want)
			}
			sources := newSourceCache()
			sources.seedProjectSnapshot(&snapshot)
			_, err = prepareRuntimeGeneration(index, nil, sources)
			if err == nil || !strings.Contains(err.Error(), "glade.yml") {
				t.Errorf("expected stale project configuration to be rejected, got %v", err)
			}
		})
	}
}
