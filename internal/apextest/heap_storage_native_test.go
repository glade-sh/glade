package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestLongLocalHeapStorageNativeGrid(t *testing.T) {
	checkLocalHeapStorageGrid(t, "long_storage", "longStorage", "HeapLongTest")
}

func TestRecordFieldHeapStorageNativeGrid(t *testing.T) {
	checkLocalHeapStorageGrid(t, "record_storage", "recordStorage", "HeapRecordTest")
}

func checkLocalHeapStorageGrid(t *testing.T, family, method, prefix string) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", "heap_pricing", family)
	body := readFixtureFile(t, filepath.Join(fixture, "body.apex"))
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 38 {
		t.Fatalf("got %d native rows, want 38", len(rows))
	}
	for i, row := range rows {
		major := 50 + i%19
		route := "isTest"
		if i >= 19 {
			route = "anonymous"
		}
		api := fmt.Sprintf("%d.0", major)
		if row["api"] != api || row["method"] != method || row["route"] != route {
			t.Fatalf("unexpected native row for %s: %v", api, row)
		}
		t.Run(api+"/"+route, func(t *testing.T) {
			if route == "anonymous" {
				index := flowRefsIndex(t, api, nil, nil)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
				checkAnonymousHeapMeasurement(t, index, runner, api, body, row["message"])
				return
			}
			class := fmt.Sprintf("%s%d", prefix, major)
			source := "@IsTest private class " + class + " { @IsTest static void " + method + "() {\n" + body + "\n} }"
			index := flowRefsIndex(t, api, map[string]string{class: source}, nil)
			report := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected a single measurement, got %+v", report.Summary())
			}
			result := report.Suites[0].Cases[0]
			if result.Problem == nil {
				t.Fatalf("missing observation: %+v", result)
			}
			if got := result.Problem.Type + ": " + result.Problem.Message; got != row["message"] {
				t.Fatalf("got %s, native %s", got, row["message"])
			}
		})
	}
}

func checkAnonymousHeapMeasurement(t *testing.T, index typesys.Index, runner *conformanceRunner, api, source, want string) {
	t.Helper()
	prepared, err := PrepareAnonymousSource(source, index, api)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := runner.newMachine()
	if err := prepared.RegisterRuntime(machine); err != nil {
		t.Fatal(err)
	}
	_, err = machine.Execute(program)
	var problem *vm.RuntimeError
	if !errors.As(err, &problem) {
		t.Fatalf("expected an observation assertion, got %v", err)
	}
	if got := problem.Type + ": " + problem.Message; got != want {
		t.Errorf("got %q, native %q", got, want)
	}
}

func TestAnonymousHeapPricingNativeGrid(t *testing.T) {
	const fixture = "testdata/conformance/heap_pricing/anonymous"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	methods := []string{"collectionCosts", "objectCosts", "probeCost", "scalarCosts", "spans"}
	if len(rows) != 19*len(methods) {
		t.Fatalf("got %d anonymous observations", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			index := flowRefsIndex(t, api, nil, nil)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			for i, method := range methods {
				row := rows[(major-50)*len(methods)+i]
				if row["api"] != api || row["route"] != "anonymous" || row["method"] != method {
					t.Fatalf("unexpected native row: %v", row)
				}
				t.Run(method, func(t *testing.T) {
					source := readFixtureFile(t, filepath.Join(fixture, method+".apex"))
					checkAnonymousHeapMeasurement(t, index, runner, api, source, row["message"])
				})
			}
		})
	}
}
