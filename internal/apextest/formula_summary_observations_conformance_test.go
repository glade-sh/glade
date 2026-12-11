package apextest

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

type formulaSummaryNativeCell struct {
	API    string          `json:"api"`
	Route  string          `json:"route"`
	Status string          `json:"status"`
	Value  json.RawMessage `json:"value"`
}

type formulaSummaryNativeRow struct {
	Label       string                     `json:"label"`
	Anonymous   string                     `json:"anonymous"`
	NamedSource string                     `json:"namedSource"`
	Cells       []formulaSummaryNativeCell `json:"cells"`
}

func TestFormulaSummaryObservationsConformance(t *testing.T) {
	var data struct {
		APIVersions            []string                  `json:"apiVersions"`
		Routes                 []string                  `json:"routes"`
		ShapeCount             int                       `json:"shapeCount"`
		NativeObservationCount int                       `json:"nativeObservationCount"`
		Objects                map[string]string         `json:"objects"`
		Rows                   []formulaSummaryNativeRow `json:"rows"`
	}
	raw, err := os.ReadFile("testdata/conformance/formula_summary_observations.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if strings.Join(data.APIVersions, ",") != "62.0,67.0,68.0" || strings.Join(data.Routes, ",") != "anonymous,istest" || data.ShapeCount != 16 || len(data.Rows) != data.ShapeCount || data.NativeObservationCount != 96 || len(data.Objects) != 2 {
		t.Fatal("incomplete native formula/summary matrix")
	}
	labels, cells := map[string]bool{}, 0
	for _, row := range data.Rows {
		if row.Label == "" || labels[row.Label] || row.Anonymous == "" || row.NamedSource == "" || len(row.Cells) != 6 {
			t.Fatalf("invalid/repeated native shape %s", row.Label)
		}
		labels[row.Label] = true
		seen := map[string]bool{}
		for _, cell := range row.Cells {
			key := cell.API + "/" + cell.Route
			if seen[key] || (cell.API != "62.0" && cell.API != "67.0" && cell.API != "68.0") || (cell.Route != "anonymous" && cell.Route != "istest") || cell.Status != "runtime" || len(cell.Value) == 0 {
				t.Fatalf("invalid native cell %s/%s", row.Label, key)
			}
			seen[key] = true
			cells++
		}
	}
	if cells != data.NativeObservationCount {
		t.Fatalf("native observations: %d", cells)
	}
	for _, api := range data.APIVersions {
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			counts := newConformanceCountLog(t, "FormulaSummaryObservations", api)
			baseIndex := formulaSummaryObservationIndex(t, api, nil, data.Objects)
			org := orgFromIndex(baseIndex)
			org.APIVersion = api
			if err := applyConfiguredTestPermissions(&org, loadProjectForTest(t, baseIndex.Project.Root)); err != nil {
				t.Fatal(err)
			}
			base := newConformanceRunner(t, baseIndex, conformanceRunnerOptions{LinkProject: true, Org: &org})
			assertCapturedPermissionAssignments(t, base.orgSource, "P10DProbeAccess", "P10EProbeAccess")
			for _, row := range data.Rows {
				for _, cell := range row.Cells {
					if cell.API != api {
						continue
					}
					route := cell.Route
					if route == "istest" {
						route = "isTest"
					}
					counts.Run(t, route, row.Label, row.Label+"/"+cell.Route, func(t *testing.T) {
						execErr := executeFormulaSummaryObservation(t, base, api, cell.Route, row, data.Objects)
						var runtimeErr *vm.RuntimeError
						if !errors.As(execErr, &runtimeErr) || listSObjectCastExceptionType(runtimeErr.Type) != "System.AssertException" {
							t.Fatalf("missing terminal native observation: %v", execErr)
						}
						marker := "P|" + row.Label + "|"
						message := runtimeErr.ExceptionMessage()
						_, payload, found := strings.Cut(message, marker)
						if !found || strings.Count(message, marker) != 1 {
							t.Fatalf("missing native marker: %v", execErr)
						}
						var expected, observed map[string]any
						if err := json.Unmarshal(cell.Value, &expected); err != nil {
							t.Fatal(err)
						}
						if err := json.Unmarshal([]byte(payload), &observed); err != nil {
							t.Fatalf("local observation %q: %v", payload, err)
						}
						// JSON object member ordering is transport framing. Every
						// observed field, value and null distinction stays exact.
						if !reflect.DeepEqual(expected, observed) {
							t.Fatalf("native=%s; local=%s", cell.Value, payload)
						}
					})
				}
			}
		})
	}
}

func executeFormulaSummaryObservation(t *testing.T, base *conformanceRunner, api, route string, row formulaSummaryNativeRow, objects map[string]string) error {
	t.Helper()
	classes := map[string]string{}
	if route == "istest" {
		classes["FormulaSummaryObservationSpec"] = row.NamedSource
	}
	index := formulaSummaryObservationIndex(t, api, classes, objects)
	analysis := sema.Analyze(index)
	if index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("native metadata/source accepted; local diagnostics=%v %v", index.Diagnostics, analysis.Diagnostics)
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Base: base, LinkProject: true, Org: base.orgSource})
	if route == "anonymous" {
		anonymous := sema.AnalyzeAnonymous(index, row.Anonymous, api)
		program, compileErr := vm.CompileAnonymousWithOptions(row.Anonymous, vm.CompileOptions{APIVersion: api})
		if anonymous.HasErrors() || compileErr != nil {
			t.Fatalf("native anonymous executes; local diagnostics=%v compile=%v", anonymous.Diagnostics, compileErr)
		}
		_, execErr := runner.execute(program)
		return execErr
	}
	cases := Discover(index, Options{SelectedClasses: []string{"FormulaSummaryObservationSpec"}, SelectedMethod: "observe"})
	if len(cases) != 1 {
		t.Fatalf("named observation discovery: %d", len(cases))
	}
	methods, methodErrors := compileTestMethods(cases)
	programs, programErrors := compileTestInvokePrograms(cases)
	key := testCaseKey(cases[0])
	if methodErrors[key] != nil || programErrors[key] != nil {
		t.Fatalf("named compile: %v %v", methodErrors[key], programErrors[key])
	}
	machine := runner.newMachine()
	if err := machine.RegisterMethod(methods[key]); err != nil {
		t.Fatal(err)
	}
	machine.EnableTestContext()
	_, execErr := machine.ExecuteInClass(programs[key], cases[0].ClassName)
	return execErr
}

func formulaSummaryObservationIndex(t *testing.T, api string, classes, objects map[string]string) typesys.Index {
	t.Helper()
	index := nativeBoundaryIndex(t, api, classes, objects)
	root := index.Project.Root
	configureCapturedFixturePermissions(t, root, "testdata/conformance/formula_summary_observations", "P10DProbeAccess", "P10EProbeAccess")
	return loadTestIndex(t, root)
}

// TestFormulaSummaryGuardNativeConformance replays the fixture access guards
// recorded separately from the formula and summary behavior matrix.
func TestFormulaSummaryGuardNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/formula_summary_observations"
	var metadata struct {
		Objects map[string]string `json:"objects"`
	}
	raw, err := os.ReadFile(fixture + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &metadata); err != nil {
		t.Fatal(err)
	}
	captures := map[string]map[string]map[string]any{}
	for _, row := range readNativeTSV(t, fixture+"/org.tsv") {
		api, id := row["api"], row["id"]
		if row["route"] != "anonymous" || (id != "D_GUARD" && id != "E_GUARD") {
			t.Fatalf("unexpected guard row: %v", row)
		}
		if captures[api] == nil {
			captures[api] = map[string]map[string]any{}
		}
		if captures[api][id] != nil {
			t.Fatalf("duplicate guard %s/%s", api, id)
		}
		var expected map[string]any
		if err := json.Unmarshal([]byte(row["value"]), &expected); err != nil {
			t.Fatal(err)
		}
		captures[api][id] = expected
	}
	if len(captures) != 19 {
		t.Fatalf("guard API count = %d", len(captures))
	}
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		t.Run(api, func(t *testing.T) {
			expected := captures[api]
			if len(expected) != 2 {
				t.Fatalf("incomplete native guard rows for %s", api)
			}
			index := formulaSummaryObservationIndex(t, api, nil, metadata.Objects)
			org := orgFromIndex(index)
			org.APIVersion = api
			if err := applyConfiguredTestPermissions(&org, loadProjectForTest(t, index.Project.Root)); err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			program, err := vm.CompileAnonymousWithOptions(formulaSummaryGuardSource, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			observed := map[string]map[string]any{}
			for _, line := range result.Debug {
				payload, ok := strings.CutPrefix(line, "GUARD|")
				if !ok {
					continue
				}
				id, value, ok := strings.Cut(payload, "|")
				if !ok || observed[id] != nil {
					t.Fatalf("invalid guard result %s", line)
				}
				var observation map[string]any
				if err := json.Unmarshal([]byte(value), &observation); err != nil {
					t.Fatal(err)
				}
				observed[id] = observation
			}
			if !reflect.DeepEqual(observed, expected) {
				t.Fatalf("native=%v; Glade=%v", expected, observed)
			}
		})
	}
}

const formulaSummaryGuardSource = `Savepoint original = Database.setSavepoint();
List<Schema.DescribeFieldResult> formulaFields = new List<Schema.DescribeFieldResult>{
    ProbeTile__c.OptionalText__c.getDescribe(), ProbeTile__c.FindSpace__c.getDescribe(),
    ProbeTile__c.FindCaption__c.getDescribe(), ProbeTile__c.FindCase__c.getDescribe(),
    ProbeTile__c.FindStart__c.getDescribe(), ProbeTile__c.FindZero__c.getDescribe(),
    ProbeTile__c.FindHigh__c.getDescribe(), ProbeTile__c.FindOptional__c.getDescribe()
};
Boolean allReadable = true;
for (Schema.DescribeFieldResult field : formulaFields) allReadable = allReadable && field.isAccessible();
Id actor = UserInfo.getUserId();
Integer dAssignments = [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :actor AND PermissionSet.Name = 'P10DProbeAccess'];
Integer eAssignments = [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :actor AND PermissionSet.Name = 'P10EProbeAccess'];
ProbeTile__c tile = new ProbeTile__c(Name='Synthetic guard tile', OptionalText__c='Find');
insert tile;
insert new ProbeDot__c(Name='Synthetic guard dot', ParentTile__c=tile.Id);
ProbeTile__c readBack = [SELECT OptionalText__c,FindSpace__c,FindCaption__c,FindCase__c,FindStart__c,FindZero__c,FindHigh__c,FindOptional__c, DotCount__c FROM ProbeTile__c WHERE Id = :tile.Id];
System.debug('GUARD|D_GUARD|'+JSON.serialize(new Map<String,Object>{
    'fieldsRead'=>formulaFields.size(), 'allReadable'=>allReadable,
    'assignmentCount'=>dAssignments,'readBackComplete'=>readBack.Id==tile.Id,'stage'=>'begin'
}));
System.debug('GUARD|E_GUARD|'+JSON.serialize(new Map<String,Object>{
    'assignmentCount'=>eAssignments,'countAccessible'=>ProbeTile__c.DotCount__c.getDescribe().isAccessible(),
    'parentAccessible'=>ProbeDot__c.ParentTile__c.getDescribe().isAccessible(),
    'value'=>readBack.DotCount__c,'readBackComplete'=>readBack.Id==tile.Id,'stage'=>'begin'
}));
Database.rollback(original);`
