package vm

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// These VM unit routes execute the same owned Apex bodies as the native
// assignment_save_routes captures, with methods, metadata and triggers
// registered directly. Project loading and test-runner twins live in apextest.
var assignmentSaveVMExceptionRecordID = regexp.MustCompile(`with id [A-Za-z0-9]{15}([A-Za-z0-9]{3})?;`)

func TestAssignmentSaveVMAnonymousAPIRoutes(t *testing.T) {
	testAssignmentSaveVMAPIRoutes(t, "assignment_save_routes", "anonymous")
}

func TestAssignmentSaveVMIsTestAPIRoutes(t *testing.T) {
	testAssignmentSaveVMAPIRoutes(t, "assignment_save_routes", "istest")
}

func TestAssignmentSaveVMScalarAndFilteredAnonymousAndIsTestAPIRoutes(t *testing.T) {
	testAssignmentSaveVMAPIRoutes(t, "assignment_save_edge_routes")
}

func TestAssignmentSaveVMScalarAndFilteredAdditionalAnonymousAPIRoutes(t *testing.T) {
	const fixture = "assignment_save_edge_routes"
	testAssignmentSaveVMAPIVersions(t, fixture, assignmentSaveVMAdditionalAPIs(t, fixture, "anonymous"), "anonymous")
}

func TestAssignmentSaveVMScalarAndFilteredIsTestAPI50(t *testing.T) {
	testAssignmentSaveVMAPIVersions(t, "assignment_save_edge_routes", []string{"50.0"}, "istest")
}

func TestAssignmentSaveVMUserModeAnonymousAndIsTestAPIRoutes(t *testing.T) {
	testAssignmentSaveVMAPIRoutes(t, "assignment_save_user_routes")
}

func testAssignmentSaveVMAPIRoutes(t *testing.T, fixture string, routes ...string) {
	t.Helper()
	testAssignmentSaveVMAPIVersions(t, fixture, []string{"62.0", "67.0"}, routes...)
}

func assignmentSaveVMAdditionalAPIs(t *testing.T, fixture, route string) []string {
	t.Helper()
	var apis []string
	for version := 50; version <= 68; version++ {
		if version == 62 || version == 67 {
			continue
		}
		path := filepath.Join("..", "apextest", "testdata", "conformance", fixture, fmt.Sprintf("api%d", version), route, "org.tsv")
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

func testAssignmentSaveVMAPIVersions(t *testing.T, fixture string, apis []string, routes ...string) {
	t.Helper()
	if len(routes) == 0 {
		routes = []string{"anonymous", "istest"}
	}
	root := filepath.Join("..", "apextest", "testdata", "conformance", fixture)
	raw, err := os.ReadFile(filepath.Join(root, "project", "force-app", "main", "default", "classes", "AssignmentSaveProbe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	caseTable, err := os.ReadFile(filepath.Join(root, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	caseCount := strings.Count(strings.TrimSpace(string(caseTable)), "\n")
	source := string(raw)
	_, observe, ok := strings.Cut(source, "public static void observe(List<SObject> rows, Map<Id,SObject> oldRows, Boolean beforeEvent) {")
	if !ok {
		t.Fatal("missing native observer")
	}
	observe, run, ok := strings.Cut(observe, "    public static String run(String caseId) {")
	if !ok {
		t.Fatal("missing native entry")
	}
	observe = strings.TrimSuffix(strings.TrimSpace(observe), "}")
	run = strings.TrimSuffix(strings.TrimSpace(run), "}")
	run = strings.TrimSuffix(strings.TrimSpace(run), "}")
	triggerSource, err := os.ReadFile(filepath.Join(root, "project", "force-app", "main", "default", "triggers", "AssignmentSaveLead.trigger"))
	if err != nil {
		t.Fatal(err)
	}
	operations := []string{"update"}
	if strings.Contains(string(triggerSource), "before insert") {
		operations = append(operations, "insert")
	}
	rowsByAPI := assignmentSaveVMNativeRows(t, root, apis, routes, caseCount)
	for _, api := range slices.Sorted(maps.Keys(rowsByAPI)) {
		compile := func(body string) ir.Program {
			t.Helper()
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			return program
		}
		observeProgram, runProgram := compile(observe), compile(run)
		trigger := compile("AssignmentSaveProbe.observe(Trigger.new, Trigger.oldMap, Trigger.isBefore);")
		seed := sync.OnceValues(func() (storage.OrgState, error) {
			return assignmentSaveOrgSeed(api)
		})
		for _, route := range routes {
			for _, row := range rowsByAPI[api][route] {
				id := row.id
				t.Run(api+"/"+route+"/"+id, func(t *testing.T) {
					t.Parallel()
					compile := func(body string) ir.Program {
						t.Helper()
						program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						return program
					}
					template, err := seed()
					if err != nil {
						t.Fatal(err)
					}
					org := template.Clone()
					machine := New(nil)
					machine.SetOrg(&org)
					machine.SetCurrentUser(org.Objects["User"].Records[storage.DefaultUserID])
					if err := machine.RegisterClass(Class{Name: "AssignmentSaveProbe", APIVersion: api, Access: "public", StaticFields: map[string]Field{
						"rejectAt": {Name: "rejectAt", Type: "String", Static: true, Access: "public", Value: String(""), InitialValue: String("")},
						"events":   {Name: "events", Type: "List<String>", Static: true, Access: "public", Value: List(), InitialValue: List()},
					}, Methods: map[string]Method{
						"observe": {Name: "AssignmentSaveProbe.observe", ClassName: "AssignmentSaveProbe", IsStatic: true, Access: "public", APIVersion: api, ReturnType: "void", Params: []Param{{Name: "rows", Type: "List<SObject>"}, {Name: "oldRows", Type: "Map<Id,SObject>"}, {Name: "beforeEvent", Type: "Boolean"}}, Program: observeProgram},
						"run":     {Name: "AssignmentSaveProbe.run", ClassName: "AssignmentSaveProbe", IsStatic: true, Access: "public", APIVersion: api, ReturnType: "String", Params: []Param{{Name: "caseId", Type: "String"}}, Program: runProgram},
					}}); err != nil {
						t.Fatal(err)
					}
					for _, object := range []string{"Lead", "Case"} {
						for _, operation := range operations {
							for _, timing := range []string{triggerTimingBefore, triggerTimingAfter} {
								if err := machine.RegisterTrigger(Trigger{Name: "AssignmentSave" + object, Object: object, Timing: timing, Operation: operation, APIVersion: api, Program: trigger}); err != nil {
									t.Fatal(err)
								}
							}
						}
					}
					program := compile("System.assert(false, 'ASSIGN_SAVE|" + id + "|' + AssignmentSaveProbe.run('" + id + "'));")
					if route == "istest" {
						machine.EnableTestContext()
						if err := machine.RegisterMethod(Method{Name: "AssignmentSaveUnit.observe", ClassName: "AssignmentSaveUnit", IsStatic: true, Access: "public", APIVersion: api, Modifiers: []string{"isTest"}, Program: program}); err != nil {
							t.Fatal(err)
						}
						_, err = machine.ExecuteTestInClass(compile("AssignmentSaveUnit.observe();"), "AssignmentSaveUnit")
					} else {
						_, err = machine.Execute(program)
					}
					var fault *RuntimeError
					if !errors.As(err, &fault) {
						t.Fatalf("native observation completed; VM=%v", err)
					}
					var got, want map[string]any
					if err := json.Unmarshal([]byte(row.value), &want); err != nil {
						t.Fatalf("invalid native observation: %v", err)
					}
					if want["exception"] == "System.SecurityException" {
						message := assignmentSaveVMExceptionRecordID.ReplaceAllString(fault.ExceptionMessage(), "with id <id>;")
						got = map[string]any{"exception": fault.Type, "message": message}
						if text, ok := want["message"].(string); ok {
							want["message"] = assignmentSaveVMMaskedID(text)
						}
					} else {
						if !strings.HasSuffix(fault.Type, "AssertException") {
							t.Fatalf("native observation completed; VM=%v", err)
						}
						_, payload, ok := strings.Cut(fault.ExceptionMessage(), "ASSIGN_SAVE|"+id+"|")
						if !ok || json.Unmarshal([]byte(payload), &got) != nil {
							t.Fatalf("invalid observation: %v", err)
						}
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("native %s:%d=%v; VM=%v", row.path, row.line, want, got)
					}
				})
			}
		}
	}
}

// Each row uses the same assignment metadata and queue. Its VM receives a
// private org so that triggers and DML can change records independently.
func assignmentSaveOrgSeed(api string) (storage.OrgState, error) {
	org := storage.NewOrgState()
	org.APIVersion = api
	storage.EnsureDeterministicPlatformData(&org)
	for _, object := range []string{"Lead", "Case", "Group"} {
		storage.EnsureStandardObject(&org, object)
	}
	for _, object := range []string{"Lead", "Case"} {
		state := org.Objects[object]
		field, value := "Company", "Route"
		if object == "Case" {
			field, value = "Origin", "Web"
		}
		if err := json.Unmarshal([]byte(fmt.Sprintf(`{"assignmentRules":[{"name":"AssignmentSaveRule","active":true,"entries":[{"assignedTo":"AssignmentSaveQueue","assignedToType":"Queue","criteria":[{"field":%q,"operation":"equals","value":%q}]}]}]}`, field, value)), &state.Definition); err != nil {
			return storage.OrgState{}, err
		}
		org.Objects[object] = state
	}
	group := org.Objects["Group"]
	queue := storage.ID("00G000000000001")
	if group.Records == nil {
		group.Records = map[storage.ID]storage.Record{}
	}
	group.Records[queue] = storage.Record{Object: "Group", ID: queue, Fields: map[string]storage.Value{"Type": storage.StringValue("Queue"), "DeveloperName": storage.StringValue("AssignmentSaveQueue")}}
	org.Objects["Group"] = group
	return org, nil
}

type assignmentSaveVMNativeRow struct {
	id, value, path string
	line            int
}

// assignmentSaveVMNativeRows reads the native rows of each capture directory.
// A capture directory can hold rows for several APIs; group them by the API
// each row records.
func assignmentSaveVMNativeRows(t *testing.T, root string, apis, routes []string, caseCount int) map[string]map[string][]assignmentSaveVMNativeRow {
	t.Helper()
	rowsByAPI := map[string]map[string][]assignmentSaveVMNativeRow{}
	seen := map[string]assignmentSaveVMNativeRow{}
	for _, captureAPI := range apis {
		for _, route := range routes {
			path := filepath.Join(root, "api"+strings.TrimSuffix(captureAPI, ".0"), route, "org.tsv")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			caseIDs := map[string]struct{}{}
			for line, row := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
				cells := strings.SplitN(row, "\t", 4)
				if len(cells) != 4 || cells[2] != route {
					t.Fatalf("invalid native row %q", row)
				}
				api := cells[1]
				if api == captureAPI {
					caseIDs[cells[0]] = struct{}{}
				}
				if rowsByAPI[api] == nil {
					rowsByAPI[api] = map[string][]assignmentSaveVMNativeRow{}
				}
				nativeRow := assignmentSaveVMNativeRow{id: cells[0], value: cells[3], path: path, line: line + 2}
				key := api + "\x00" + route + "\x00" + nativeRow.id
				if first, ok := seen[key]; ok {
					// Several capture directories record the same API; their
					// observations must agree, and the case runs once.
					if assignmentSaveVMMaskedID(first.value) != assignmentSaveVMMaskedID(nativeRow.value) {
						t.Fatalf("native %s:%d=%s disagrees with %s:%d=%s", nativeRow.path, nativeRow.line, nativeRow.value, first.path, first.line, first.value)
					}
					continue
				}
				seen[key] = nativeRow
				rowsByAPI[api][route] = append(rowsByAPI[api][route], nativeRow)
			}
			if len(caseIDs) != caseCount {
				t.Fatalf("%s: native cases for API %s = %d; cases = %d", path, captureAPI, len(caseIDs), caseCount)
			}
		}
	}
	return rowsByAPI
}

// Earlier captures write the masked record ID as [ID].
func assignmentSaveVMMaskedID(value string) string {
	return strings.ReplaceAll(value, "with id [ID];", "with id <id>;")
}

// The API 62 and 67 capture directories both hold rows for every API from 50
// to 68. Each native row runs once per API and route; reading both directories
// must not schedule the same case twice.
func TestAssignmentSaveVMNativeRowsRunOncePerAPIRoute(t *testing.T) {
	for _, fixture := range []string{"assignment_save_routes", "assignment_save_edge_routes", "assignment_save_user_routes"} {
		root := filepath.Join("..", "apextest", "testdata", "conformance", fixture)
		caseTable, err := os.ReadFile(filepath.Join(root, "cases.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		caseCount := strings.Count(strings.TrimSpace(string(caseTable)), "\n")
		rowsByAPI := assignmentSaveVMNativeRows(t, root, []string{"62.0", "67.0"}, []string{"anonymous", "istest"}, caseCount)
		for api, byRoute := range rowsByAPI {
			for route, rows := range byRoute {
				seen := map[string]string{}
				for _, row := range rows {
					if first, ok := seen[row.id]; ok {
						t.Errorf("%s API %s %s: case %s scheduled again from %s:%d (first %s)", fixture, api, route, row.id, row.path, row.line, first)
						continue
					}
					seen[row.id] = fmt.Sprintf("%s:%d", row.path, row.line)
				}
				if len(seen) != caseCount {
					t.Errorf("%s API %s %s: %d distinct cases; want %d", fixture, api, route, len(seen), caseCount)
				}
			}
		}
	}
}
