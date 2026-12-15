package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestInheritedFinalVersionNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/inherited-final-constructor-assignment"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 20 {
		t.Fatalf("unexpected native row count, got %d", len(records)-1)
	}
	classes := make(map[string]string)
	for _, name := range []string{"C126Scope", "C126Test"} {
		data, err := os.ReadFile(filepath.Join(dir, name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		classes[name] = string(data)
	}
	for _, row := range records[1:] {
		row := row
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			if row[2] != "istest" {
				t.Fatal(row[2])
			}
			var want []struct {
				ExceptionType string `json:"exception_type"`
				Message       string `json:"message"`
				Method        string `json:"method"`
				Status        string `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil || len(want) != 1 || want[0].Status != "fail" {
				t.Fatalf("invalid native result: %s %v", row[3], err)
			}
			index := nativeBoundaryIndex(t, row[1], classes, nil)
			diagnostics := append(index.Diagnostics, sema.Analyze(index).Diagnostics...)
			if nativeObservationHasErrors(diagnostics) {
				t.Fatalf("native test executes; diagnostics=%v", diagnostics)
			}
			cases := Discover(index, Options{SelectedClasses: []string{"C126Test"}, SelectedMethod: want[0].Method})
			if len(cases) != 1 {
				t.Fatalf("test discovery: %v", cases)
			}
			methods, methodErrors := compileTestMethods(cases)
			programs, programErrors := compileTestInvokePrograms(cases)
			key := testCaseKey(cases[0])
			if methodErrors[key] != nil || programErrors[key] != nil {
				t.Fatalf("test compilation: %v %v", methodErrors[key], programErrors[key])
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			if err := machine.RegisterMethod(methods[key]); err != nil {
				t.Fatal(err)
			}
			machine.EnableTestContext()
			_, err := machine.ExecuteInClass(programs[key], cases[0].ClassName)
			var runtimeErr *vm.RuntimeError
			if !errors.As(err, &runtimeErr) {
				t.Fatalf("missing native failure: %v", err)
			}
			qualified := *runtimeErr
			qualified.Type = flowRefsExceptionType(qualified.Type)
			if !nativeObservationFailureMatches(&qualified, want[0].ExceptionType, want[0].Message) {
				t.Fatalf("native %s: %s; local %v", want[0].ExceptionType, want[0].Message, err)
			}
		})
	}
}
