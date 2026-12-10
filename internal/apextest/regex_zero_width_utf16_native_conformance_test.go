package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRegexZeroWidthUTF16NativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/regex-zero-width-utf16"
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
				ExceptionType *string  `json:"exception_type"`
				Message       *string  `json:"message"`
				Method        string   `json:"method"`
				Status        string   `json:"status"`
				Debug         []string `json:"debug"`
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
			result, err := machine.ExecuteInClass(programs[key], test.ClassName)
			if err != nil || native[0].Status != "pass" || native[0].ExceptionType != nil || native[0].Message != nil || !strings.EqualFold(native[0].Method, method) {
				t.Fatalf("native %+v; Glade error %v", native[0], err)
			}
			want := make([]string, len(native[0].Debug))
			for i, line := range native[0].Debug {
				want[i] = html.UnescapeString(line)
			}
			if !reflect.DeepEqual(want, result.Debug) {
				t.Fatalf("native debug %q; Glade debug %q", want, result.Debug)
			}

		})
	}
}
