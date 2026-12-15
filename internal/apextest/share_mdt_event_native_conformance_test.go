package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Native rows for four shapes from a corpus run, captured
// from scratch orgs, with a complete API 50.0–68.0 matrix for the runAs
// access and event fixtures:
//
//   - SOQL on a custom object's __Share table, as the administrator and as a
//     runAs user whose profile has no object access of its own;
//   - MasterLabel, DeveloperName and custom fields of a custom metadata type in
//     a USER_MODE query by a runAs user holding a Custom Metadata Types grant;
//   - BatchApexErrorEvent publication with field values from a named test;
//   - ORDER BY MasterLabel and Label on a custom metadata type.
//
// Provenance: docs/native-evidence/share_mdt_native_fixtures/native-run.md.
// Each fixture holds the owned project, cases.tsv and the capture's org.tsv.
// Tainted rows are skipped unless their debug output independently captures
// the saved method's failed SaveResults. A row asserts either the test method
// outcomes or the anonymous debug line at the recorded API.
type shareMdtFixture struct {
	dir string
	// classes lists the test classes of the project that the istest rows run.
	classes map[string]string
}

var shareMdtFixtures = []shareMdtFixture{
	{dir: "share_mdt_basic_queries", classes: map[string]string{"t_share": "ShareProbeTest"}},
	{dir: "share_mdt_runas_access", classes: map[string]string{"t_runas": "RunAsProbeTest"}},
	{dir: "share_table_visibility", classes: map[string]string{"t_runas": "RunAsProbeTest"}},
	{dir: "share_mdt_profile_grant", classes: map[string]string{"t_prof": "ProfProbeTest"}},
	{dir: "share_mdt_event_runas", classes: map[string]string{"t_evt": "EvtProbeTest"}},
	{dir: "share_event_trigger_visibility", classes: map[string]string{"t_evt": "ShareEventProbeTest"}},
	{dir: "event_trigger_parent_visibility", classes: map[string]string{"t_parent": "ShareEventProbeTest"}},
	{dir: "event_subscriber_unrelated_visibility", classes: map[string]string{"t_neighbor": "ShareEventProbeTest"}},
}

var (
	shareMdtUUID      = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	shareMdtMethodRow = regexp.MustCompile(`; (\w+)=(?:Pass|Fail)`)
)

func shareMdtNormalize(text string) string {
	text = strings.ReplaceAll(text, "&#124;", "|")
	text = strings.ReplaceAll(text, `\n`, "\n")
	text = shareMdtUUID.ReplaceAllString(text, "UUID")
	text = strings.TrimPrefix(text, "System.")
	return strings.TrimSpace(text)
}

// shareMdtNativeMethods splits "m1=Fail x; m2=Fail y" into method -> outcome.
func shareMdtNativeMethods(outcome string) map[string]string {
	out := map[string]string{}
	locs := shareMdtMethodRow.FindAllStringSubmatchIndex("; "+outcome, -1)
	text := "; " + outcome
	for i, loc := range locs {
		end := len(text)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		method := text[loc[2]:loc[3]]
		value := text[loc[3]+1 : end]
		value = strings.TrimPrefix(strings.TrimPrefix(value, "Fail "), "Pass ")
		out[method] = value
	}
	return out
}

func TestShareMdtEventNativeConformance(t *testing.T) {
	for _, fixture := range shareMdtFixtures {
		fixture := fixture
		t.Run(fixture.dir, func(t *testing.T) {
			dir := filepath.Join("testdata", "conformance", fixture.dir)
			raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			cases := map[string][2]string{}
			caseRaw, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			for n, line := range strings.Split(strings.TrimSpace(string(caseRaw)), "\n") {
				if n == 0 && line == "id\troute\tfile" {
					continue
				}
				fields := strings.Split(line, "\t")
				if len(fields) < 3 {
					t.Fatalf("invalid case row %q", line)
				}
				cases[fields[0]] = [2]string{fields[1], fields[2]}
			}
			lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
			header := strings.Split(lines[0], "\t")
			column := map[string]int{}
			for i, name := range header {
				column[name] = i
			}
			for _, name := range []string{"id", "api", "route", "outcome", "residue"} {
				if _, ok := column[name]; !ok {
					t.Fatalf("org.tsv lacks column %s", name)
				}
			}
			// NATIVE share_mdt_runas_access/org.tsv:7 and :8. The ungranted
			// mNone and sNone type describes change between 53.0 and 54.0.
			fullMatrix := fixture.dir == "share_mdt_runas_access" || fixture.dir == "share_mdt_event_runas" ||
				fixture.dir == "share_event_trigger_visibility" || fixture.dir == "event_subscriber_unrelated_visibility"
			missing := map[[2]string]bool{}
			if fullMatrix {
				for id := range cases {
					for _, api := range nativeAPIs50Through68() {
						missing[[2]string{id, api}] = true
					}
				}
			}
			indexes := map[string]*shareMdtProject{}
			testResults := map[string]map[string]string{}
			parentMethods := map[string]map[string]bool{}
			asserted := 0
			for n, line := range lines[1:] {
				fields := strings.Split(line, "\t")
				if len(fields) < len(header) {
					t.Fatalf("org.tsv:%d short row", n+2)
				}
				id, api, route := fields[column["id"]], fields[column["api"]], fields[column["route"]]
				if fullMatrix {
					key := [2]string{id, api}
					if !missing[key] || route != cases[id][0] {
						t.Fatalf("org.tsv:%d unexpected or duplicate case %s/%s/%s", n+2, id, api, route)
					}
					delete(missing, key)
				}
				outcome, residue := fields[column["outcome"]], fields[column["residue"]]
				// These API 68 scripts record the saved methods' failed SaveResults
				// in their debug output, independently of the async audit residue.
				savedAPI68Event := fixture.dir == "share_mdt_event_runas" && api == "68.0" &&
					route == "anonymous" && residue == "tainted:async:publish" && (id == "evt_a" || id == "evt4_a")
				if strings.HasPrefix(residue, "tainted") && !savedAPI68Event {
					continue
				}
				c, ok := cases[id]
				if !ok {
					t.Fatalf("org.tsv:%d case %s is not in cases.tsv", n+2, id)
				}
				label := id + "/" + api + "/" + route
				if fixture.dir == "event_trigger_parent_visibility" && fields[column["compiled"]] == "false" {
					asserted++
					t.Run(label+"/consolidated-source", func(t *testing.T) {
						index := shareMdtIndex(t, dir, api, false)
						diagnostics := append(index.Diagnostics, sema.Analyze(index).Diagnostics...)
						var problems []string
						for _, d := range diagnostics {
							if d.Severity != diagnostic.Error {
								continue
							}
							if d.Range == nil {
								t.Fatalf("missing source position: %+v", d)
							}
							position := d.Range.Start
							if d.NativePosition != nil {
								position = *d.NativePosition
							}
							name := strings.TrimSuffix(filepath.Base(d.File), filepath.Ext(d.File))
							problems = append(problems, fmt.Sprintf("%s: %s @ %d:%d", name, d.NativeMessage, position.Line, position.Column))
						}
						sort.Strings(problems)
						if got := strings.Join(problems, "; "); got != outcome {
							t.Fatalf("org.tsv:%d native <%s>, Glade <%s>", n+2, outcome, got)
						}
					})
					continue
				}
				project := indexes[api]
				if project == nil {
					project = loadShareMdtProject(t, dir, api)
					// NATIVE event subscriber share visibility internal/apextest/testdata/conformance/share_event_trigger_visibility/org.tsv:2 istest 62.0
					// NATIVE event subscriber share visibility internal/apextest/testdata/conformance/share_event_trigger_visibility/org.tsv:3 istest 67.0
					if fullMatrix || fixture.dir == "share_event_trigger_visibility" || fixture.dir == "event_trigger_parent_visibility" {
						for _, class := range project.index.Types {
							if class.EffectiveAPIVersion != fields[column["class_api"]] {
								t.Fatalf("org.tsv:%d class %s replayed at %s, want %s", n+2, class.Name, class.EffectiveAPIVersion, api)
							}
						}
						for _, trigger := range project.index.Triggers {
							if trigger.EffectiveAPIVersion != fields[column["trigger_api"]] {
								t.Fatalf("org.tsv:%d trigger %s replayed at %s, want %s", n+2, trigger.Name, trigger.EffectiveAPIVersion, api)
							}
						}
					}
					indexes[api] = project
				}
				if route == "istest" {
					want := shareMdtNativeMethods(outcome)
					if len(want) == 0 {
						t.Fatalf("org.tsv:%d no method outcomes in %q", n+2, outcome)
					}
					got := testResults[label]
					if got == nil {
						got = project.runTestClass(t, fixture.classes[id])
						testResults[label] = got
					}
					if fixture.dir == "event_trigger_parent_visibility" && parentMethods[api] == nil {
						parentMethods[api] = map[string]bool{}
					}
					for method, expected := range want {
						if seen := parentMethods[api]; seen != nil {
							if seen[method] {
								t.Fatalf("duplicate native method %s at API %s", method, api)
							}
							seen[method] = true
						}
						asserted++
						t.Run(label+"/"+method, func(t *testing.T) {
							actual, ok := got[method]
							if !ok {
								t.Fatalf("Glade did not run %s", method)
							}
							if shareMdtNormalize(actual) != shareMdtNormalize(expected) {
								t.Fatalf("NATIVE %s org.tsv:%d %s %s\nnative <%s>\nGlade  <%s>", fixture.dir, n+2, route, api, shareMdtNormalize(expected), shareMdtNormalize(actual))
							}
						})
					}
					continue
				}
				asserted++
				t.Run(label, func(t *testing.T) {
					actual := project.runAnonymous(t, filepath.Join(dir, c[1]))
					if shareMdtNormalize("OUT:"+actual) != shareMdtNormalize(outcome) {
						t.Fatalf("NATIVE %s org.tsv:%d %s %s\nnative <%s>\nGlade  <OUT:%s>", fixture.dir, n+2, route, api, shareMdtNormalize(outcome), shareMdtNormalize(actual))
					}
				})
			}
			if len(missing) > 0 {
				t.Fatalf("missing native case/API pairs: %v", missing)
			}
			if fixture.dir == "event_trigger_parent_visibility" {
				for _, api := range conformanceAPIs50Through68() {
					methods := parentMethods[api]
					if len(methods) == 0 {
						t.Fatalf("missing native parent visibility results at %s", api)
					}
					for method := range testResults["t_parent/"+api+"/istest"] {
						if !methods[method] {
							t.Fatalf("missing native parent visibility result for %s at %s", method, api)
						}
					}
				}
			}
			if asserted == 0 {
				t.Fatal("no native row asserted")
			}
		})
	}
}

// The class-level profile capture covers 62.0 and 67.0. The method archive
// also covers the change in ungranted describe access between 53.0 and 54.0.
func TestShareMdtProfileGrantNativeMethods(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "share_mdt_profile_grant")
	rows := readNativeTSV(t, filepath.Join(dir, "native-methods.tsv"))
	for _, api := range nativeAPIs50Through68() {
		t.Run(api, func(t *testing.T) {
			project := loadShareMdtProject(t, dir, api)
			got := project.runTestClass(t, "ProfProbeTest")
			seen := map[string]bool{}
			for _, row := range rows {
				if row["api"] != api {
					continue
				}
				method := row["method"]
				if seen[method] || row["status"] != "fail" {
					t.Fatalf("unexpected native row for %s: %v", method, row)
				}
				seen[method] = true
				want := row["exception_type"] + ": " + row["message"]
				if got[method] != want {
					t.Errorf("%s: got %q, want %q", method, got[method], want)
				}
			}
			if !seen["granted"] || !seen["ungranted"] || len(seen) != 2 {
				t.Fatal("expected one granted and one ungranted native outcome")
			}
		})
	}
}

type shareMdtProject struct {
	index typesys.Index
	api   string
}

func loadShareMdtProject(t *testing.T, dir, api string) *shareMdtProject {
	t.Helper()
	index := shareMdtIndex(t, dir, api, true)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("native accepted project at %s; Glade: %v %v", api, index.Diagnostics, analysis.Diagnostics)
	}
	return &shareMdtProject{index: index, api: api}
}

// Match the live probe's identifier repair. In the consolidated class the
// unqualified enum reference otherwise binds to its Boolean parameter.
func eventParentRuntimeClass(source string) string {
	return strings.ReplaceAll(source, "accessLevel", "useAccessLevel")
}

func shareMdtIndex(t *testing.T, dir, api string, runtimeProbe bool) typesys.Index {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(dir, "project")
	err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		text := string(raw)
		if runtimeProbe && filepath.Base(dir) == "event_trigger_parent_visibility" && entry.Name() == "ShareEventProbeTest.cls" {
			text = eventParentRuntimeClass(text)
		}
		if name == "sfdx-project.json" || strings.HasSuffix(name, ".cls-meta.xml") || strings.HasSuffix(name, ".trigger-meta.xml") {
			text = strings.NewReplacer("62.0", api, "67.0", api).Replace(text)
		}
		writeFile(t, filepath.Join(root, name), text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return loadTestIndex(t, root)
}

// runTestClass returns "Type: message" (or "pass") by method name.
func (p *shareMdtProject) runTestClass(t *testing.T, class string) map[string]string {
	t.Helper()
	run := Run(p.index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	out := map[string]string{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem == nil {
				out[c.MethodName] = "pass"
				continue
			}
			out[c.MethodName] = c.Problem.Type + ": " + c.Problem.Message
		}
	}
	return out
}

// runAnonymous runs one anonymous script and returns the text after "OUT:".
func (p *shareMdtProject) runAnonymous(t *testing.T, file string) string {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	analysis := sema.AnalyzeAnonymous(p.index, string(raw), p.api)
	program, err := vm.CompileAnonymousWithOptions(string(raw), vm.CompileOptions{APIVersion: p.api})
	if analysis.HasErrors() || err != nil {
		t.Fatalf("native accepted anonymous; Glade: %v %v", analysis.Diagnostics, err)
	}
	org := orgFromIndex(p.index)
	org.APIVersion = p.api
	result, err := newConformanceRunner(t, p.index, conformanceRunnerOptions{LinkProject: true, Org: &org}).execute(program)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range result.Debug {
		if rest, ok := strings.CutPrefix(line, "OUT:"); ok {
			return rest
		}
	}
	t.Fatalf("no OUT: line in %v", result.Debug)
	return ""
}

// A namespaced project loads no SetupEntityAccess rows for a permission set's
// custom metadata type grant (applyProjectSecurityEntityGrants), and no native
// row covers namespaced grants. Such a project keeps the earlier unrestricted
// read for a runAs user instead of denying a granted user.
func TestShareMdtNamespacedProjectKeepsCustomMetadataRead(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "share_mdt_runas_access")
	root := t.TempDir()
	source := filepath.Join(dir, "project")
	err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, _ := filepath.Rel(source, path)
		text := string(raw)
		if name == "sfdx-project.json" {
			text = strings.Replace(text, `"namespace":""`, `"namespace":"synthns"`, 1)
		}
		writeFile(t, filepath.Join(root, name), text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	project := &shareMdtProject{index: index, api: "62.0"}
	got := project.runTestClass(t, "RunAsProbeTest")["mFull"]
	if !strings.Contains(got, `\"m_desc\":\"true,true\"`) && !strings.Contains(got, `"m_desc":"true,true"`) {
		t.Fatalf("granted runAs user lost custom metadata access in a namespaced project: %s", got)
	}
}
