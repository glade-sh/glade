package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestEventBusNonEventExceptionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/eventbus-nonevent-exception"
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
		if len(row) != 5 || cases[row[0]] != nil {
			t.Fatalf("invalid or duplicate case: %v", row)
		}
		cases[row[0]] = row
	}
	if len(cases) != 2 {
		t.Fatalf("saved cases: %d", len(cases))
	}
	rows := read("org.tsv")
	apis := conformanceAPIs50Through68()
	if len(rows) != len(cases)*len(apis) {
		t.Fatalf("native rows: %d", len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if len(row) != 4 || seen[row[0]+"/"+row[1]] {
			t.Fatalf("invalid or duplicate native row: %v", row)
		}
		seen[row[0]+"/"+row[1]] = true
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
			path := filepath.Join(root, "force-app/main/default/classes", c[2])
			writeFile(t, path, string(src))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			className, method, found := strings.Cut(c[3], ".")
			if !found || !strings.EqualFold(method, native[0].Method) {
				t.Fatal("invalid or mismatched native method")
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
			if native[0].Status != "fail" || runtimeErr.Type != native[0].ExceptionType || runtimeErr.ExceptionMessage() != native[0].Message {
				t.Fatalf("native %s: %s; Glade %s: %s", native[0].ExceptionType, native[0].Message, runtimeErr.Type, runtimeErr.ExceptionMessage())
			}
		})
	}
	for id := range cases {
		for _, api := range apis {
			if !seen[id+"/"+api] {
				t.Errorf("missing native row for %s at %s", id, api)
			}
		}
	}
}
