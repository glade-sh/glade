package apextest

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const assignmentSaveFixture = "testdata/conformance/assignment_save_routes"

var assignmentSaveExceptionRecordID = regexp.MustCompile(`with id [A-Za-z0-9]{15}([A-Za-z0-9]{3})?;`)

// A capture folder can append other APIs, each with its own facts block. A
// block carries the digest of its own rows, unless the folder API's block
// carries the digest of the complete table.
func readAssignmentSaveNative(t *testing.T, fixture, folderAPI, api, route string) map[string]map[string]any {
	t.Helper()
	base := filepath.Join(fixture, "api"+strings.TrimSuffix(folderAPI, ".0"), route)
	raw, err := os.ReadFile(filepath.Join(base, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	note, err := os.ReadFile(filepath.Join(base, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(string(raw), "\n")
	rowsByAPI := map[string][]string{}
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		cells := strings.SplitN(line, "\t", 4)
		if len(cells) != 4 || cells[2] != route {
			t.Fatalf("invalid native row %q", line)
		}
		rowsByAPI[cells[1]] = append(rowsByAPI[cells[1]], line)
	}
	// The shared saved capture appends each API's source digests to one facts
	// note; its folder block carries the digest of the complete table.
	if filepath.Base(fixture) == "assignment_save_user_routes" && route == "istest" && folderAPI == "67.0" {
		if len(rowsByAPI[api]) == 0 || !strings.Contains(string(note), fmt.Sprintf("org_tsv_sha256=%x\n", sha256.Sum256(raw))) {
			t.Fatalf("incomplete shared native capture for %s", api)
		}
		return checkAssignmentSaveCapture(t, fixture, api, route, "", string(note), rowsByAPI[api], true)
	}
	// A single facts block can also cover the whole table, listing every
	// captured API and the row count next to the complete-table digest.
	if apis := slices.Sorted(maps.Keys(rowsByAPI)); len(apis) > 1 && strings.Contains(string(note), "\napis="+strings.Join(apis, ",")+"\n") {
		for _, required := range []string{"api=" + folderAPI + "\n", fmt.Sprintf("rows=%d\n", assignmentSaveRowCount(rowsByAPI)), fmt.Sprintf("org_tsv_sha256=%x\n", sha256.Sum256(raw))} {
			if len(rowsByAPI[api]) == 0 || !strings.Contains(string(note), required) {
				t.Fatalf("incomplete shared native capture for %s: %s", api, required)
			}
		}
		return checkAssignmentSaveCapture(t, fixture, api, route, "", strings.Replace(string(note), "api="+folderAPI+"\n", "api="+api+"\n", 1), rowsByAPI[api], true)
	}
	factsByAPI := map[string]string{}
	sections := strings.Split(string(note), "\n\n")
	for i, facts := range sections {
		if i < len(sections)-1 {
			facts += "\n"
		}
		apiLine, _, _ := strings.Cut(facts, "\n")
		captureAPI, ok := strings.CutPrefix(apiLine, "api=")
		if !ok || captureAPI == "" || factsByAPI[captureAPI] != "" {
			t.Fatalf("invalid native capture API line %q", apiLine)
		}
		factsByAPI[captureAPI] = facts
	}
	if len(rowsByAPI) != len(factsByAPI) || len(rowsByAPI[api]) == 0 || factsByAPI[folderAPI] == "" {
		t.Fatalf("native rows and run facts must cover the same APIs, including %s and %s", folderAPI, api)
	}
	completeTable := strings.Contains(factsByAPI[folderAPI], fmt.Sprintf("org_tsv_sha256=%x\n", sha256.Sum256(raw)))
	var result map[string]map[string]any
	for captureAPI, rows := range rowsByAPI {
		table := lines[0] + strings.Join(rows, "")
		captured := checkAssignmentSaveCapture(t, fixture, captureAPI, route, table, factsByAPI[captureAPI], rows, completeTable)
		if captureAPI == api {
			result = captured
		}
	}
	return result
}

func assignmentSaveRowCount(rowsByAPI map[string][]string) int {
	total := 0
	for _, rows := range rowsByAPI {
		total += len(rows)
	}
	return total
}

func checkAssignmentSaveCapture(t *testing.T, fixture, api, route, raw, note string, lines []string, completeTable bool) map[string]map[string]any {
	t.Helper()
	required := []string{"api=" + api + "\n", "context=" + route + "\n", "native_complete=true\n", "deployment_success=true\n"}
	if !completeTable {
		required = append(required, fmt.Sprintf("org_tsv_sha256=%x\n", sha256.Sum256([]byte(raw))))
	}
	for _, required := range required {
		if !strings.Contains(note, required) {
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
		if !strings.Contains(note, fmt.Sprintf("source_sha256:%s=%x\n", filepath.ToSlash(rel), digest)) {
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
		if !strings.Contains(note, fmt.Sprintf("source_sha256:%s=%x\n", name, sha256.Sum256(source))) {
			t.Fatalf("native source changed: %s", name)
		}
	}
	observationsPerCase := 1
	if strings.Contains(note, "\nindependent_repeats=2\n") {
		observationsPerCase = 3
	}
	rows := map[string]map[string]any{}
	observations := map[string]int{}
	for _, line := range lines {
		cells := strings.SplitN(line, "\t", 4)
		id := cells[0]
		var value map[string]any
		if json.Unmarshal([]byte(cells[3]), &value) != nil || value == nil {
			t.Fatalf("invalid native payload %s", id)
		}
		if prior := rows[id]; prior != nil && !reflect.DeepEqual(prior, value) {
			t.Fatalf("native observations disagree for %s at %s", id, api)
		}
		rows[id] = value
		observations[id]++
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
		if count := observations[id]; count != observationsPerCase {
			t.Fatalf("native observations for %s at %s = %d, want %d", id, api, count, observationsPerCase)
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

// Native repeats across APIs 50.0–68.0 start at line 1218 of
// testdata/conformance/assignment_save_routes/api62/anonymous/org.tsv.
func TestAssignmentSaveAdditionalAnonymousAPIs(t *testing.T) {
	testAssignmentSaveAdditionalAPIs(t, assignmentSaveFixture, "62.0", "anonymous")
}

func TestAssignmentSaveNativeConformanceIsTestVersions(t *testing.T) {
	testAssignmentSaveAdditionalAPIs(t, assignmentSaveFixture, "62.0", "named_istest")
}

func TestAssignmentSaveNativeConformanceAnonymousVersions(t *testing.T) {
	testAssignmentSaveAdditionalAPIs(t, assignmentSaveFixture, "67.0", "anonymous")
}

func TestAssignmentSaveNamedNativeConformanceAdditionalAPIs(t *testing.T) {
	testAssignmentSaveAdditionalAPIs(t, assignmentSaveFixture, "67.0", "named_istest")
}

func TestAssignmentSaveScalarAndFilteredNativeConformanceAPIRoutes(t *testing.T) {
	testAssignmentSaveNativeAPIRoutes(t, "testdata/conformance/assignment_save_edge_routes")
}

func TestAssignmentSaveScalarAndFilteredNativeAdditionalAnonymousAPIRoutes(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_edge_routes"
	testAssignmentSaveNativeAPIs(t, fixture, assignmentSaveAdditionalAPIs(t, fixture, "anonymous"), "", "anonymous")
}

// Native repeats across APIs 50.0–68.0 start at line 1256 of
// testdata/conformance/assignment_save_edge_routes/api67/istest/org.tsv.
func TestAssignmentSaveScalarAndFilteredAdditionalIsTestAPIs(t *testing.T) {
	testAssignmentSaveAdditionalAPIs(t, "testdata/conformance/assignment_save_edge_routes", "67.0", "named_istest")
}

func TestAssignmentSaveScalarAndFilteredNativeIsTestAPI50(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_edge_routes"
	testAssignmentSaveNativeAPIs(t, fixture, []string{"50.0"}, "", "named_istest")
}

func TestAssignmentSaveUserModeAnonymousNativeConformanceAdditionalAPIs(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_user_routes"
	testAssignmentSaveAdditionalAPIs(t, fixture, "62.0", "anonymous")
	testAssignmentSaveAdditionalAPIs(t, fixture, "67.0", "anonymous")
}

func TestAssignmentSaveUserModeNamedNativeConformanceAdditionalAPIs(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_user_routes"
	testAssignmentSaveAdditionalAPIs(t, fixture, "62.0", "named_istest")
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
	testAssignmentSaveNativeAPIs(t, fixture, []string{"62.0", "67.0"}, "", routes...)
}

func testAssignmentSaveAdditionalAPIs(t *testing.T, fixture, folderAPI, route string) {
	t.Helper()
	var apis []string
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		if api != folderAPI {
			apis = append(apis, api)
		}
	}
	testAssignmentSaveNativeAPIs(t, fixture, apis, folderAPI, route)
}

func assignmentSaveAdditionalAPIs(t *testing.T, fixture, route string) []string {
	t.Helper()
	var apis []string
	for version := 50; version <= 68; version++ {
		if version == 62 || version == 67 {
			continue
		}
		path := filepath.Join(fixture, fmt.Sprintf("api%d", version), route, "org.tsv")
		if _, err := os.Stat(path); err == nil {
			apis = append(apis, fmt.Sprintf("%d.0", version))
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	if len(apis) == 0 {
		t.Fatal("no additional native captures")
	}
	return apis
}

const assignmentSaveUserFixture = "testdata/conformance/assignment_save_user_routes"

type assignmentSaveRunnerRoute struct {
	name     string
	parallel int
	cache    bool
}

var (
	assignmentSaveDirectRoutes = []string{"anonymous", "named_istest"}
	assignmentSaveSerialRun    = assignmentSaveRunnerRoute{"runner_serial", 1, false}
	assignmentSaveParallelRun  = assignmentSaveRunnerRoute{"runner_parallel", 2, false}
	assignmentSaveCacheRuns    = []assignmentSaveRunnerRoute{{"runner_cache_cold", 1, true}, {"runner_cache_restored", 1, true}, {"runner_cache_restored_parallel", 2, true}}
	assignmentSaveAllRuns      = slices.Concat([]assignmentSaveRunnerRoute{assignmentSaveSerialRun, assignmentSaveParallelRun}, assignmentSaveCacheRuns)
)

func testAssignmentSaveNativeAPI(t *testing.T, fixture, api string, routes []string, runs ...assignmentSaveRunnerRoute) {
	t.Helper()
	testAssignmentSaveNativeAPIPart(t, fixture, api, routes, 0, 1, runs...)
}

func testAssignmentSaveNativeAPIs(t *testing.T, fixture string, apis []string, captureAPI string, routes ...string) {
	t.Helper()
	if len(routes) == 0 {
		routes = assignmentSaveDirectRoutes
	}
	var runs []assignmentSaveRunnerRoute
	if captureAPI == "" && slices.Contains(routes, "named_istest") {
		runs = assignmentSaveAllRuns
	}
	testAssignmentSaveNativeSelection(t, fixture, apis, captureAPI, routes, 0, 1, runs)
}

func testAssignmentSaveNativeAPIPart(t *testing.T, fixture, api string, routes []string, part, parts int, runs ...assignmentSaveRunnerRoute) {
	t.Helper()
	testAssignmentSaveNativeSelection(t, fixture, []string{api}, "", routes, part, parts, runs)
}

func testAssignmentSaveNativeSelection(t *testing.T, fixture string, apis []string, captureAPI string, routes []string, part, parts int, runs []assignmentSaveRunnerRoute) {
	t.Helper()
	restoreDisk := EnableDiskCacheForTesting()
	t.Cleanup(restoreDisk)
	t.Cleanup(InvalidateRuntimeCaches)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			folderAPI := api
			if captureAPI != "" {
				folderAPI = captureAPI
			}
			native := map[string]map[string]map[string]any{}
			for _, route := range routes {
				nativeRoute := route
				if route == "named_istest" {
					nativeRoute = "istest"
				}
				native[nativeRoute] = readAssignmentSaveNative(t, fixture, folderAPI, api, nativeRoute)
			}
			if len(runs) != 0 && native["istest"] == nil {
				native["istest"] = readAssignmentSaveNative(t, fixture, folderAPI, api, "istest")
			}
			root := copyAssignmentSaveProject(t, fixture, api)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native project accepted; diagnostics=%v %v", index.Diagnostics, analysis.Diagnostics)
			}
			own := Discover(index, Options{SelectedClasses: []string{"AssignmentSaveObservationTest"}})
			for name, rows := range native {
				if len(own) != len(rows) {
					t.Fatalf("%s: discovered=%d; native=%d", name, len(own), len(rows))
				}
			}
			if parts > 1 {
				// Assign each captured method to one group and retain discovery order.
				// Cache runs replay the same group for all three cache states.
				names := slices.Sorted(maps.Keys(native["istest"]))
				selected := names[part*len(names)/parts : (part+1)*len(names)/parts]
				own = slices.DeleteFunc(own, func(c TestCase) bool {
					_, keep := slices.BinarySearch(selected, c.MethodName)
					return !keep
				})
				if len(own) != len(selected) {
					t.Fatalf("discovered %d of %d captured methods for part %d of %d", len(own), len(selected), part+1, parts)
				}
			}
			if len(routes) != 0 {
				testAssignmentSaveDirectRoutes(t, api, index, own, native, routes)
			}
			for _, route := range runs {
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

func testAssignmentSaveDirectRoutes(t *testing.T, api string, index typesys.Index, own []TestCase, native map[string]map[string]map[string]any, routes []string) {
	t.Helper()
	// The VM installs catalog objects on demand, as the product runner does.
	org := orgFromIndexLazy(index)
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
				if !errors.As(err, &fault) {
					t.Fatalf("native observation completed; project=%v", err)
				}
				want := native[nativeRoute][row.MethodName]
				if want["exception"] == "System.SecurityException" {
					message := assignmentSaveExceptionRecordID.ReplaceAllString(fault.ExceptionMessage(), "with id <id>;")
					got := map[string]any{"exception": fault.Type, "message": message}
					// Earlier captures write the masked record ID as [ID].
					if text, ok := want["message"].(string); ok {
						want = maps.Clone(want)
						want["message"] = strings.ReplaceAll(text, "with id [ID];", "with id <id>;")
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("native=%v; project=%v", want, got)
					}
					return
				}
				if !strings.HasSuffix(fault.Type, "AssertException") {
					t.Fatalf("native observation completed; project=%v", err)
				}
				assertAssignmentSavePayload(t, row.MethodName, fault.ExceptionMessage(), want)
			})
		}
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

// TestAssignmentSaveUserModeAdditionalSavedAPIs replays the saved capture in
// the same project at each additional source API.
func TestAssignmentSaveUserModeAdditionalSavedAPIs(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_user_routes"
	const className = "AssignmentSaveObservationTest"
	recordID := regexp.MustCompile(`\b(?:00Q|500)[a-zA-Z0-9]{12}(?:[a-zA-Z0-9]{3})?\b`)
	apis := []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "68.0"}
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "api67", "istest", "org.tsv")) {
		if row["api"] != "67.0" && !slices.Contains(apis, row["api"]) {
			t.Fatalf("unexpected API in shared assignment capture: %q", row["api"])
		}
	}
	for _, api := range apis {
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			want := readAssignmentSaveNative(t, fixture, "67.0", api, "istest")
			project := copyAssignmentSaveProject(t, fixture, api)
			index := loadTestIndex(t, project)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native project accepted; diagnostics=%v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{className}, NoDiskCache: true, Parallelism: 2, ParallelMethods: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(want) {
				t.Fatalf("expected %d native test results, got %+v", len(want), run.Summary())
			}
			for _, result := range run.Suites[0].Cases {
				id := result.MethodName
				t.Run(id, func(t *testing.T) {
					if want[id] == nil || result.Problem == nil {
						t.Fatalf("missing native observation: %+v", result.Problem)
					}
					if want[id]["exception"] == "System.SecurityException" {
						got := recordID.ReplaceAllString(result.Problem.Message, "[ID]")
						if strings.TrimPrefix(result.Problem.Type, "System.") != "SecurityException" || got != want[id]["message"] {
							t.Fatalf("native=%v; Glade=%s: %s", want[id], result.Problem.Type, got)
						}
						return
					}
					if !strings.HasSuffix(result.Problem.Type, "AssertException") {
						t.Fatalf("missing native assertion: %+v", result.Problem)
					}
					assertAssignmentSavePayload(t, id, result.Problem.Message, want[id])
				})
			}
		})
	}
}
