package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestTaskAccountChildRelationshipNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/task-account-child-relationship"
	read := func(name string) [][]string {
		t.Helper()
		f, err := os.Open(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.Comma = '\t'
		rows, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows[1:]
	}
	cases := map[string][]string{}
	for _, row := range read("cases.tsv") {
		cases[row[0]] = row
	}
	rows := read("org.tsv")
	if len(rows) != 2*19 {
		t.Fatalf("native rows: %d", len(rows))
	}
	for _, row := range rows {
		row := row
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			c, ok := cases[row[0]]
			if !ok || row[2] != "istest" {
				t.Fatal("missing saved-test case")
			}
			var native []struct {
				ExceptionType string `json:"exception_type"`
				Message       string `json:"message"`
				Method        string `json:"method"`
				Status        string `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[3]), &native); err != nil || len(native) != 1 {
				t.Fatalf("invalid native observation: %v", err)
			}
			src, err := os.ReadFile(filepath.Join(fixture, c[2]))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			path := filepath.Join(root, "force-app/main/default/classes", filepath.Base(c[2]))
			writeFile(t, path, string(src))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			className, method, found := strings.Cut(c[3], ".")
			if !found {
				t.Fatal("invalid method")
			}
			discovered := Discover(index, Options{SelectedClasses: []string{className}})
			if len(discovered) != 1 || !strings.EqualFold(discovered[0].MethodName, method) {
				t.Fatalf("unexpected discovered methods: %v", discovered)
			}
			methods, methodErrors := compileTestMethods(discovered)
			programs, programErrors := compileTestInvokePrograms(discovered)
			test := discovered[0]
			key := testCaseKey(test)
			if methodErrors[key] != nil || programErrors[key] != nil {
				t.Fatalf("compile: %v %v", methodErrors[key], programErrors[key])
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			machine.EnableTestContext()
			machine.SetTestSeeAllData(test.SeeAllData)
			if err := machine.RegisterMethod(methods[key]); err != nil {
				t.Fatal(err)
			}
			_, err = machine.ExecuteInClass(programs[key], test.ClassName)
			var runtimeErr *vm.RuntimeError
			if !errors.As(err, &runtimeErr) {
				t.Fatalf("expected native failure, got %v", err)
			}
			if native[0].Status != "fail" || !strings.EqualFold(native[0].Method, method) || runtimeErr.Type != native[0].ExceptionType || !equalTaskAccountChildRelationshipObservation(native[0].Message, runtimeErr.ExceptionMessage()) {
				t.Fatalf("native %s: %s; Glade %s: %s", native[0].ExceptionType, native[0].Message, runtimeErr.Type, runtimeErr.ExceptionMessage())
			}
		})
	}
}

// Compare the transport prefix exactly and JSON values structurally: Apex maps
// have no guaranteed iteration order. Array order remains significant.
func equalTaskAccountChildRelationshipObservation(want, got string) bool {
	wi, gi := strings.Index(want, "|{"), strings.Index(got, "|{")
	if wi < 0 || gi < 0 || want[:wi] != got[:gi] {
		return false
	}
	var w, g any
	if json.Unmarshal([]byte(want[wi+1:]), &w) != nil || json.Unmarshal([]byte(got[gi+1:]), &g) != nil {
		return false
	}
	return reflect.DeepEqual(w, g)
}
