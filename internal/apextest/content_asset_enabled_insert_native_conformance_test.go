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

	"github.com/glade-sh/glade/internal/sema"
)

// Replay each captured source through the saved @IsTest route at its captured
// API. The separate Base64 source verifies the native debug transport.
func TestContentAssetEnabledInsertNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "content-asset-enabled-insert")
	readTSV := func(name string) [][]string {
		t.Helper()
		f, err := os.Open(filepath.Join(dir, name))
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
		return rows
	}
	type testSource struct {
		path, class, method string
		apis                map[string]bool
	}
	sources := map[string]testSource{}
	cases := readTSV("cases.tsv")
	if len(cases) != 4 || strings.Join(cases[0], ",") != "id,route,file,method,api" {
		t.Fatal("unexpected case matrix")
	}
	for _, row := range cases[1:] {
		if len(row) != 5 || row[1] != "istest" {
			t.Fatalf("invalid case: %q", row)
		}
		class, method, ok := strings.Cut(row[3], ".")
		if !ok || class == "" || method == "" || filepath.Base(row[2]) != class+".cls" {
			t.Fatalf("invalid source: %q", row)
		}
		apis := map[string]bool{}
		for _, api := range strings.Fields(row[4]) {
			apis[api] = true
		}
		if _, exists := sources[row[0]]; exists {
			t.Fatalf("duplicate case %s", row[0])
		}
		sources[row[0]] = testSource{row[2], class, method, apis}
	}
	rows := readTSV("org.tsv")
	if len(rows) != 13 || strings.Join(rows[0], ",") != "id,api,route,observation" {
		t.Fatal("unexpected native matrix")
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid native row %q", row)
		}
		src, ok := sources[row[0]]
		key := row[0] + "/" + row[1]
		if !ok || row[2] != "istest" || !src.apis[row[1]] || seen[key] {
			t.Fatalf("unexpected native row %q", row)
		}
		seen[key] = true
		var observation []struct {
			Debug         []string `json:"debug"`
			ExceptionType *string  `json:"exception_type"`
			Message       *string  `json:"message"`
			Method        string   `json:"method"`
			Status        string   `json:"status"`
		}
		if err := json.Unmarshal([]byte(row[3]), &observation); err != nil {
			t.Fatal(err)
		}
		if len(observation) != 1 || observation[0].Status != "pass" || observation[0].Method != src.method || observation[0].ExceptionType != nil || observation[0].Message != nil {
			t.Fatalf("unexpected native observation %s: %s", key, row[3])
		}
		want := append([]string(nil), observation[0].Debug...)
		for i := range want {
			want[i] = html.UnescapeString(want[i])
		}
		t.Run(key, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(dir, src.path))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			path := filepath.Join(root, "force-app", "main", "default", "classes", src.class+".cls")
			writeFile(t, path, string(body))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatalf("index: %v", index.Diagnostics)
			}
			if analysis := sema.Analyze(index); analysis.HasErrors() {
				t.Fatalf("named semantics: %v", analysis.Diagnostics)
			}
			tests := Discover(index, Options{SelectedClasses: []string{src.class}, SelectedMethod: src.method})
			if len(tests) != 1 {
				t.Fatalf("discovered %d tests", len(tests))
			}
			methods, methodErrors := compileTestMethods(tests)
			programs, programErrors := compileTestInvokePrograms(tests)
			methodKey := testCaseKey(tests[0])
			if methodErrors[methodKey] != nil || programErrors[methodKey] != nil {
				t.Fatalf("compile: %v %v", methodErrors[methodKey], programErrors[methodKey])
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			machine.EnableTestContext()
			if err := machine.RegisterMethod(methods[methodKey]); err != nil {
				t.Fatal(err)
			}
			result, err := machine.ExecuteInClass(programs[methodKey], tests[0].ClassName)
			if err != nil {
				t.Fatalf("native passed, Glade failed: %v", err)
			}
			var got []string
			for _, event := range result.DebugEvents {
				got = append(got, event.Message)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native debug %q; Glade %q", want, got)
			}
		})
	}
}
