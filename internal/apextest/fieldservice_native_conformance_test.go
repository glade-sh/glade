package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestFieldServiceWorkOrderNativeConformance(t *testing.T) {
	rows := runFieldServiceNativeConformance(t, "work_order", "FieldServiceWorkOrderProbe")
	cases := make(map[string]map[string]bool)
	for _, row := range rows {
		api := row[1]
		if cases[api] == nil {
			cases[api] = make(map[string]bool)
		}
		cases[api][row[0]] = true
	}
	// Four earlier captures cover only a subset of the ten cases.
	partial := map[string]int{"50.0": 2, "58.0": 1, "67.0": 8, "68.0": 5}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		want, ok := partial[api]
		if !ok {
			want = 10
		}
		if got := len(cases[api]); got != want {
			t.Errorf("API %s has %d distinct work order cases, want %d", api, got, want)
		}
	}
}

func TestFieldServiceMaintenanceDateNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "maintenance_date", "FieldServiceMaintenanceDateProbe",
		nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
}

func TestFieldServiceMaintenanceInsertWithoutScratchDefinition(t *testing.T) {
	const class = "FieldServiceMaintenanceDateProbe"
	source, err := os.ReadFile(filepath.Join("testdata", "conformance", "l1_fieldservice_maintenance_date", class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, method := range []string{"workOrderMaintenanceNeedsDate", "workOrderLineMaintenanceNeedsDate"} {
			t.Run(method+"/"+api, func(t *testing.T) {
				index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class: string(source)}, nil, nil)
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test case, got %+v", run.Summary())
				}
				if problem := run.Suites[0].Cases[0].Problem; problem != nil {
					t.Fatalf("maintenance-linked insert failed: %+v", problem)
				}
			})
		}
	}
}

func runFieldServiceNativeConformance(t *testing.T, family, class string, metadata ...nativeBoundaryMetadata) [][]string {
	t.Helper()
	root := filepath.Join("testdata", "conformance", "l1_fieldservice_"+family)
	source, err := os.ReadFile(filepath.Join(root, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(root, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], "\t") != "case\tapi\tstatus\tmessage\tfields\tsource" {
		t.Fatal("missing Field Service observations")
	}
	for i, row := range rows[1:] {
		method, api := row[0], row[1]
		want := []string{row[2], row[3], row[4]}
		t.Run(method+"/"+api, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", method, root, i+2, row[5], api)
			if strings.HasSuffix(row[5], ", Apex anonymous") {
				checkFieldServiceAnonymousRows(t, root, method, api, want)
				return
			}
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class: string(source)}, nil, nil, metadata...)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test case, got %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if want[0] == "SUCCESS" {
				if problem != nil {
					t.Fatalf("native succeeded, Glade reported %+v", problem)
				}
				return
			}
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatalf("expected DML observation %q, got %+v", want, problem)
			}
			_, payload, found := strings.Cut(problem.Message, "DML|")
			var got []string
			if !found || json.Unmarshal([]byte(payload), &got) != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("native DML result %q, Glade reported %q", want, problem.Message)
			}
		})
	}
	return rows[1:]
}

func checkFieldServiceAnonymousRows(t *testing.T, root, method, api string, want []string) {
	t.Helper()
	probe := readSavedApexFixture(t, filepath.Join(root, method+".apex")) +
		"\n" + readSavedApexFixture(t, filepath.Join(root, "observeRows.apex"))
	index := nativeBoundaryIndexWithClassAPIs(t, api, nil, nil, nil,
		nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","features":["FieldService:1"]}`})
	analysis := sema.AnalyzeAnonymous(index, probe, api)
	program, err := vm.CompileAnonymousWithOptions(probe, vm.CompileOptions{APIVersion: api})
	if analysis.HasErrors() || err != nil {
		t.Fatalf("anonymous compile: %v %v", analysis.Diagnostics, err)
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
	_, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
	message := anonymousAssertionMessage(t, err)

	wantRows := [][]string{want}
	// Capture 3 records the same observation for both rows in each batch.
	if method == "productNullBatch" || method == "productNullBeforeProductInBatch" {
		wantRows = append(wantRows, want)
	}
	_, payload, found := strings.Cut(message, "DML|")
	var got [][]string
	if !found || json.Unmarshal([]byte(payload), &got) != nil || !reflect.DeepEqual(got, wantRows) {
		t.Fatalf("native DML results %q, Glade reported %q", wantRows, message)
	}
}
