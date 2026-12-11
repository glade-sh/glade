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

func TestSOSLContactParentSelectionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/sosl-contact-parent-selection"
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
	if len(rows) != 38 {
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
			path := filepath.Join(root, "force-app/main/default/classes", c[2])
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
			if native[0].Status != "fail" || runtimeErr.Type != native[0].ExceptionType {
				t.Fatalf("native exception %s; Glade %s", native[0].ExceptionType, runtimeErr.Type)
			}
			// Compare the captured JSON object semantically: map serialization order is immaterial.
			decode := func(message string) map[string]any {
				t.Helper()
				const marker = "C126_RESULT|C126SOSL_001|"
				_, payload, ok := strings.Cut(message, marker)
				if !ok {
					t.Fatalf("missing observation marker in %q", message)
				}
				var value map[string]any
				if err := json.Unmarshal([]byte(payload), &value); err != nil {
					t.Fatalf("observation: %v", err)
				}
				return value
			}
			expected, actual := decode(native[0].Message), decode(runtimeErr.ExceptionMessage())
			if !reflect.DeepEqual(actual, expected) {
				t.Fatalf("native %v; Glade %v", expected, actual)
			}
		})
	}
}

func TestSOSLContactParentSelectionSavedHelperNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "sosl_contact_parent_selection", 8, "json-615d1be633dbb763cf568e30")
}
