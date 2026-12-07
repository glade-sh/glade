package apextest

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const assignmentSaveFixture = "testdata/conformance/assignment_save_routes"

func readAssignmentSaveNative(t *testing.T, fixture, api, route string) map[string]map[string]any {
	t.Helper()
	base := filepath.Join(fixture, "api"+strings.TrimSuffix(api, ".0"), route)
	raw, err := os.ReadFile(filepath.Join(base, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	note, err := os.ReadFile(filepath.Join(base, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"api=" + api + "\n", "context=" + route + "\n", "native_complete=true\n", "deployment_success=true\n", fmt.Sprintf("org_tsv_sha256=%x\n", sha256.Sum256(raw))} {
		if !strings.Contains(string(note), required) {
			t.Fatalf("incomplete native capture: %s", required)
		}
	}
	if err := filepath.WalkDir(filepath.Join(fixture, "project"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(fixture, path)
		if err != nil {
			return err
		}
		digest := sha256.Sum256([]byte(strings.ReplaceAll(string(raw), "62.0", api)))
		if !strings.Contains(string(note), fmt.Sprintf("source_sha256:%s=%x\n", filepath.ToSlash(rel), digest)) {
			t.Errorf("native source changed: %s", rel)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cases.tsv", "anonymous.apex"} {
		source, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(note), fmt.Sprintf("source_sha256:%s=%x\n", name, sha256.Sum256(source))) {
			t.Fatalf("native source changed: %s", name)
		}
	}
	rows := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 4)
		if len(cells) != 4 || cells[1] != api || cells[2] != route || rows[cells[0]] != nil {
			t.Fatalf("invalid native row %q", line)
		}
		var value map[string]any
		if json.Unmarshal([]byte(cells[3]), &value) != nil {
			t.Fatalf("invalid native payload %s", cells[0])
		}
		rows[cells[0]] = value
	}
	table, err := os.ReadFile(filepath.Join(fixture, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	cases := strings.Split(strings.TrimSpace(string(table)), "\n")[1:]
	if len(rows) != len(cases) {
		t.Fatalf("native rows=%d; cases=%d", len(rows), len(cases))
	}
	for _, row := range cases {
		id, _, _ := strings.Cut(row, "\t")
		if rows[id] == nil {
			t.Fatalf("missing native %s", id)
		}
	}
	return rows
}

func assertAssignmentSavePayload(t *testing.T, id, message string, want map[string]any) {
	t.Helper()
	_, payload, ok := strings.Cut(message, "ASSIGN_SAVE|"+id+"|")
	var got map[string]any
	if !ok || json.Unmarshal([]byte(payload), &got) != nil {
		t.Fatalf("missing observation: %s", message)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("native=%v; project=%v", want, got)
	}
}

// Each API version is its own top-level test: both together ran 190-364 s in
// one CI shard, which the scheduler could not balance as one test. The
// original name keeps 62.0, so its duration history stays valid.
func TestAssignmentSaveNativeConformanceAPIRoutes(t *testing.T) {
	testAssignmentSaveNativeAPIs(t, assignmentSaveFixture, []string{"62.0"})
}

func TestAssignmentSaveNativeConformanceAPIRoutes67(t *testing.T) {
	testAssignmentSaveNativeAPIs(t, assignmentSaveFixture, []string{"67.0"})
}

func TestAssignmentSaveScalarAndFilteredNativeConformanceAPIRoutes(t *testing.T) {
	testAssignmentSaveNativeAPIRoutes(t, "testdata/conformance/assignment_save_edge_routes")
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes(t *testing.T) {
	testAssignmentSaveNativeAPIRoutes(t, "testdata/conformance/assignment_save_user_routes")
}

func TestAssignmentSaveAlreadyOwnedNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_edge_routes"
	const method = "Lead_update_options_alreadyowned_partial"
	// The F1 pair and the scratch-org capture without a deployed Lead rule
	// both preserve all queue owners and observe just the original save.
	const native = `{"assigned":3,"errors":[],"events":["before:3:0","after:3:0"],"exception":"none","owners":{"Keep0":"queue","Keep2":"queue","Reject":"queue"},"stored":3,"successes":[true,true,true]}`
	var want map[string]any
	if err := json.Unmarshal([]byte(native), &want); err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := copyAssignmentSaveProject(t, fixture, api)
			if err := os.Remove(filepath.Join(root, "force-app", "main", "default", "assignmentRules", "Lead.assignmentRules-meta.xml")); err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			options := Options{SelectedClasses: []string{"AssignmentSaveObservationTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1}
			cases := Discover(index, options)
			if len(cases) != 1 {
				t.Fatalf("discovered %d cases, want 1", len(cases))
			}
			report := RunCasesContext(context.Background(), index, options, cases)
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("missing observation: %+v", report.Suites)
			}
			row := report.Suites[0].Cases[0]
			if row.Problem == nil || !strings.HasSuffix(row.Problem.Type, "AssertException") {
				t.Fatalf("missing native observation: %+v", row)
			}
			assertAssignmentSavePayload(t, method, row.Problem.Message, want)
		})
	}
}

// Separate top-level tests let the Apex test shards distribute the bulk saves.
func TestCaseAssignmentWithoutActiveRule50To55(t *testing.T) {
	testCaseAssignmentWithoutActiveRule(t, 50, 55)
}

func TestCaseAssignmentWithoutActiveRule56To61(t *testing.T) {
	testCaseAssignmentWithoutActiveRule(t, 56, 61)
}

func TestCaseAssignmentWithoutActiveRule62To68(t *testing.T) {
	testCaseAssignmentWithoutActiveRule(t, 62, 68)
}

func testCaseAssignmentWithoutActiveRule(t *testing.T, first, last int) {
	t.Helper()
	const fixture = "testdata/conformance/assignment_save_no_default/org.tsv"
	raw, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	type observation struct{ exception, message string }
	native := map[string]map[string]observation{}
	for line, row := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		columns := strings.SplitN(row, "\t", 5)
		if len(columns) != 5 || columns[2] != "istest" {
			t.Fatalf("invalid native row on line %d", line+2)
		}
		method, api := columns[0], columns[1]
		if native[api] == nil {
			native[api] = map[string]observation{}
		}
		if _, exists := native[api][method]; exists {
			t.Fatalf("duplicate native row for %s at %s", method, api)
		}
		native[api][method] = observation{columns[3], columns[4]}
	}
	families := map[string][]string{
		"assignment_save_routes": {
			"Case_insert_options_chunk", "Case_insert_setoptions_chunk", "Case_insert_scalar_before_atomic",
			"Case_insert_statement_after_atomic", "Case_update_statement_before_atomic",
		},
		"assignment_save_edge_routes": {"Case_update_options_outerpostbefore_partial", "Case_update_scalar_before_partial"},
	}
	for version := first; version <= last; version++ {
		api := fmt.Sprintf("%d.0", version)
		for family, methods := range families {
			t.Run(family+"/"+api, func(t *testing.T) {
				t.Cleanup(InvalidateRuntimeCaches)
				root := copyAssignmentSaveProject(t, filepath.Join("testdata/conformance", family), api)
				for _, object := range []string{"Case", "Lead"} {
					if err := os.Remove(filepath.Join(root, "force-app", "main", "default", "assignmentRules", object+".assignmentRules-meta.xml")); err != nil {
						t.Fatal(err)
					}
				}
				index := loadTestIndex(t, root)
				opts := Options{SelectedClasses: []string{"AssignmentSaveObservationTest"}, Parallelism: 1, NoDiskCache: true}
				cases := slices.DeleteFunc(Discover(index, opts), func(c TestCase) bool { return !slices.Contains(methods, c.MethodName) })
				report := RunCasesContext(context.Background(), index, opts, cases)
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(methods) {
					t.Fatalf("expected %d named test results", len(methods))
				}
				for _, row := range report.Suites[0].Cases {
					t.Run(row.MethodName, func(t *testing.T) {
						want, ok := native[api][row.MethodName]
						if !ok || row.Problem == nil {
							t.Fatalf("missing observation for %s at %s", row.MethodName, api)
						}
						if row.Problem.Type != want.exception || row.Problem.Message != want.message {
							t.Fatalf("native %s: %s\nlocal %s: %s", want.exception, want.message, row.Problem.Type, row.Problem.Message)
						}
					})
				}
			})
		}
	}
}

func copyAssignmentSaveProject(t *testing.T, fixture, api string) string {
	t.Helper()
	root := t.TempDir()
	sourceRoot := filepath.Join(fixture, "project")
	if err := filepath.WalkDir(sourceRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(sourceRoot, path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(raw), "62.0", api))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return root
}

func testAssignmentSaveNativeAPIRoutes(t *testing.T, fixture string, routes ...string) {
	t.Helper()
	testAssignmentSaveNativeAPIs(t, fixture, []string{"62.0", "67.0"}, routes...)
}

func testAssignmentSaveNativeAPIs(t *testing.T, fixture string, apis []string, routes ...string) {
	t.Helper()
	if len(routes) == 0 {
		routes = []string{"anonymous", "named_istest"}
	}
	restoreDisk := EnableDiskCacheForTesting()
	t.Cleanup(restoreDisk)
	t.Cleanup(InvalidateRuntimeCaches)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			native := map[string]map[string]map[string]any{}
			for _, route := range routes {
				nativeRoute := route
				if route == "named_istest" {
					nativeRoute = "istest"
				}
				native[nativeRoute] = readAssignmentSaveNative(t, fixture, api, nativeRoute)
			}
			root := copyAssignmentSaveProject(t, fixture, api)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native project accepted; diagnostics=%v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			triggers, triggerErrors := compileProjectTriggers(index)
			if len(triggerErrors) != 0 {
				t.Fatal(triggerErrors)
			}
			for _, trigger := range triggers {
				if err := runner.base.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			own := Discover(index, Options{SelectedClasses: []string{"AssignmentSaveObservationTest"}})
			if len(own) != len(native["istest"]) {
				t.Fatalf("discovered=%d; native=%d", len(own), len(native["istest"]))
			}
			methods, methodErrors := compileTestMethodsForIndex(&index, own)
			programs, programErrors := compileTestInvokePrograms(own)
			for _, row := range own {
				for _, route := range routes {
					t.Run(route+"/"+row.MethodName, func(t *testing.T) {
						machine := runner.newMachine()
						machine.SetCurrentUser(org.Objects["User"].Records[storage.DefaultUserID])
						var err error
						nativeRoute := "anonymous"
						if route == "anonymous" {
							program, compileErr := vm.CompileAnonymousWithOptions("System.assert(false, 'ASSIGN_SAVE|"+row.MethodName+"|' + AssignmentSaveProbe.run('"+row.MethodName+"'));", vm.CompileOptions{APIVersion: api})
							if compileErr != nil {
								t.Fatal(compileErr)
							}
							_, err = machine.Execute(program)
						} else {
							nativeRoute = "istest"
							key := testCaseKey(row)
							if methodErrors[key] != nil || programErrors[key] != nil {
								t.Fatalf("compile: %v %v", methodErrors[key], programErrors[key])
							}
							machine.EnableTestContext()
							if err := machine.RegisterMethod(methods[key]); err != nil {
								t.Fatal(err)
							}
							_, err = machine.ExecuteTestInClass(programs[key], row.ClassName)
						}
						var fault *vm.RuntimeError
						if !errors.As(err, &fault) || !strings.HasSuffix(fault.Type, "AssertException") {
							t.Fatalf("native observation completed; project=%v", err)
						}
						assertAssignmentSavePayload(t, row.MethodName, fault.ExceptionMessage(), native[nativeRoute][row.MethodName])
					})
				}
			}
			for _, route := range []struct {
				name     string
				parallel int
				cache    bool
			}{{"runner_serial", 1, false}, {"runner_parallel", 2, false}, {"runner_cache_cold", 1, true}, {"runner_cache_restored", 1, true}, {"runner_cache_restored_parallel", 2, true}} {
				t.Run(route.name, func(t *testing.T) {
					InvalidateRuntimeCaches()
					restored := strings.HasPrefix(route.name, "runner_cache_restored")
					if restored {
						ResetPerfCounters()
					}
					report := RunCasesContext(context.Background(), index, Options{SelectedClasses: []string{"AssignmentSaveObservationTest"}, NoDiskCache: !route.cache, Parallelism: route.parallel, ParallelMethods: route.parallel > 1, RestoredRuntimeMultiWorker: route.name == "runner_cache_restored_parallel", PerfCounters: restored}, own)
					if restored && SnapshotPerfCounters().Phases.DiskCacheHits != 1 {
						t.Errorf("restored route did not use disk runtime: %+v", SnapshotPerfCounters().Phases)
					}
					results := map[string]testreport.Case{}
					for _, suite := range report.Suites {
						for _, row := range suite.Cases {
							results[row.MethodName] = row
						}
					}
					for _, row := range own {
						t.Run(row.MethodName, func(t *testing.T) {
							result, ok := results[row.MethodName]
							if !ok || result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
								t.Fatalf("missing native observation; result=%+v exclusions=%v", result, report.ExcludedClasses)
							}
							assertAssignmentSavePayload(t, row.MethodName, result.Problem.Message, native["istest"][row.MethodName])
						})
					}
				})
			}
		})
	}
}

func TestCaseSaveWithoutActiveAssignmentRule(t *testing.T) {
	rows := readNativeTSV(t, "testdata/conformance/case_save_without_assignment_rule/org.tsv")
	for _, api := range []string{"50.0", "68.0"} {
		for _, fixture := range []struct {
			family string
			count  int
		}{{"user", 13}, {"controller", 2}} {
			family := fixture.family
			t.Run(api+"/"+family, func(t *testing.T) {
				want := make(map[string]string)
				for _, row := range rows {
					if row["api"] == api && row["family"] == family {
						want[row["method"]] = "Assertion Failed: ASSIGN_SAVE|" + row["method"] + "|" + row["payload"]
					}
				}
				root := copyAssignmentSaveProject(t, "testdata/conformance/assignment_save_"+family+"_routes", api)
				for _, object := range []string{"Case", "Lead"} {
					if err := os.Remove(filepath.Join(root, "force-app", "main", "default", "assignmentRules", object+".assignmentRules-meta.xml")); err != nil {
						t.Fatal(err)
					}
				}
				index := loadTestIndex(t, root)
				options := Options{SelectedClasses: []string{"AssignmentSaveObservationTest"}, NoDiskCache: true, Parallelism: 1}
				var cases []TestCase
				for _, row := range Discover(index, options) {
					if _, ok := want[row.MethodName]; ok {
						cases = append(cases, row)
					}
				}
				if len(want) != fixture.count || len(cases) != len(want) {
					t.Fatalf("found %d test methods for %d native rows", len(cases), len(want))
				}
				report := RunCasesContext(context.Background(), index, options, cases)
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(cases) {
					t.Fatalf("missing results for %s at API %s", family, api)
				}
				for _, result := range report.Suites[0].Cases {
					t.Run(result.MethodName, func(t *testing.T) {
						if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
							t.Fatal("missing assignment observation")
						}
						if result.Problem.Message != want[result.MethodName] {
							t.Errorf("native %s\nGlade  %s", want[result.MethodName], result.Problem.Message)
						}
					})
				}
			})
		}
	}
}

func TestCaseAssignmentWithoutDefaultRule(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_without_default"
	cases := readNativeTSV(t, filepath.Join(fixture, "cases.tsv"))
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, family := range []string{"assignment_save_edge_routes", "assignment_save_routes"} {
			t.Run(api+"/"+family, func(t *testing.T) {
				var methods []string
				for _, row := range cases {
					if row["fixture"] == family {
						methods = append(methods, row["method"])
					}
				}
				want := map[string]string{}
				for _, row := range rows {
					if row["api"] == api && row["fixture"] == family {
						method := row["method"]
						if _, exists := want[method]; exists {
							t.Fatalf("duplicate native observation for %s", method)
						}
						want[method] = "Assertion Failed: ASSIGN_SAVE|" + method + "|" + row["payload"]
					}
				}
				if len(methods) == 0 || len(want) != len(methods) {
					t.Fatalf("native rows=%d, cases=%d", len(want), len(methods))
				}
				root := copyAssignmentSaveProject(t, filepath.Join("testdata/conformance", family), api)
				for _, object := range []string{"Case", "Lead"} {
					if err := os.Remove(filepath.Join(root, "force-app", "main", "default", "assignmentRules", object+".assignmentRules-meta.xml")); err != nil {
						t.Fatal(err)
					}
				}
				index := loadTestIndex(t, root)
				options := Options{SelectedClasses: []string{"AssignmentSaveObservationTest"}, NoDiskCache: true, Parallelism: 2, ParallelMethods: true}
				selected := slices.DeleteFunc(Discover(index, options), func(c TestCase) bool {
					return !slices.Contains(methods, c.MethodName)
				})
				if len(selected) != len(methods) {
					t.Fatalf("discovered %d of %d fixture methods", len(selected), len(methods))
				}
				report := RunCasesContext(context.Background(), index, options, selected)
				for _, suite := range report.Suites {
					for _, row := range suite.Cases {
						message, ok := want[row.MethodName]
						if !ok || row.Problem == nil || row.Problem.Type != "System.AssertException" || row.Problem.Message != message {
							t.Errorf("%s: want %q, got %+v", row.MethodName, message, row.Problem)
						}
						delete(want, row.MethodName)
					}
				}
				for method := range want {
					t.Errorf("missing result for %s", method)
				}
			})
		}
	}
}
