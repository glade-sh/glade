package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type nullDereferenceObservation struct {
	Method        string `json:"method"`
	Status        string `json:"status"`
	ExceptionType string `json:"exception_type"`
	Message       string `json:"message"`
}

func TestNullDereferenceDiagnosticNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/null-dereference-test-diagnostic"
	const sweep = "org-sweep.tsv"
	type probe struct {
		class, method, source string
		originalAPIs          []string
	}
	probes := make(map[string]probe)
	for _, row := range readNullDereferenceTSV(t, filepath.Join(dir, "cases.tsv"), "id\troute\tfile\tmethod\tapi") {
		id, route, file, selector := row[0], row[1], row[2], row[3]
		class, method, ok := strings.Cut(selector, ".")
		if _, duplicate := probes[id]; duplicate || !ok || route != "istest" || file != class+".cls" {
			t.Fatalf("invalid selected-test case: %q", row)
		}
		source, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		probes[id] = probe{class, method, string(source), strings.Fields(row[4])}
	}
	if len(probes) != 18 {
		t.Fatalf("got %d probes, want 18", len(probes))
	}

	expected := make(map[string]map[string]nullDereferenceObservation)
	for _, file := range []string{"org.tsv", sweep} {
		for _, row := range readNullDereferenceTSV(t, filepath.Join(dir, file), "id\tapi\troute\tobservation") {
			id, api, route := row[0], row[1], row[2]
			p, known := probes[id]
			var observations []nullDereferenceObservation
			if err := json.Unmarshal([]byte(row[3]), &observations); err != nil {
				t.Fatalf("%s/%s: %v", api, id, err)
			}
			if !known || route != "istest" || len(observations) != 1 || observations[0].Method != p.method ||
				slices.Contains(p.originalAPIs, api) == (file == sweep) {
				t.Fatalf("invalid native observation: %q", row)
			}
			selector := p.class + "." + p.method
			if expected[api] == nil {
				expected[api] = make(map[string]nullDereferenceObservation)
			}
			if _, duplicate := expected[api][selector]; duplicate {
				t.Fatalf("duplicate native observation: %s/%s", api, selector)
			}
			expected[api][selector] = observations[0]
		}
	}

	if len(expected) != 19 {
		t.Fatalf("got %d native API versions, want 19", len(expected))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		want := expected[api]
		t.Run(api, func(t *testing.T) {
			if len(want) != len(probes) {
				t.Fatalf("got %d native observations, want %d", len(want), len(probes))
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			classNames := make([]string, 0, len(probes))
			originalClass := make(map[string]string, len(probes))
			for _, p := range probes {
				name, source := p.class, p.source
				if !slices.Contains(p.originalAPIs, api) {
					name = fmt.Sprintf("ND%d_%s", version, p.class)
					source = strings.Replace(source, "class "+p.class, "class "+name, 1)
				}
				classNames = append(classNames, name)
				originalClass[name] = p.class
				path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: classNames, Parallelism: 1, NoDiskCache: true})
			seen := make(map[string]bool)
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					selector := originalClass[result.ClassName] + "." + result.MethodName
					t.Run(result.ClassName+"."+result.MethodName, func(t *testing.T) {
						if seen[selector] {
							t.Fatalf("duplicate result for %s", selector)
						}
						seen[selector] = true
						got := nullDereferenceObservation{Method: result.MethodName, Status: string(result.Status)}
						if result.Problem != nil {
							got.ExceptionType = result.Problem.Type
							got.Message = result.Problem.ResultMessage()
						}
						if row, ok := want[selector]; !ok || got != row {
							t.Errorf("got %+v, want %+v", got, row)
						}
					})
				}
			}
			for selector := range want {
				if !seen[selector] {
					t.Errorf("missing result for %s", selector)
				}
			}
		})
	}
}

// The API 67.0 review capture reports the project class name for this throw.
func TestRunNullPointerExceptionPreservesProjectType(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	writeFile(t, filepath.Join(classes, "NullPointerException.cls"),
		`public class NullPointerException extends Exception {}`)
	writeFile(t, filepath.Join(classes, "NullPointerOriginTest.cls"), `@IsTest
private class NullPointerOriginTest {
	@IsTest static void projectException() {
		throw new NullPointerException('Attempt to de-reference a null object');
	}
	@IsTest static void nullDereference() {
		String value;
		value.length();
	}
}`)
	index := loadTestIndex(t, root)
	run := Run(index, Options{SelectedClasses: []string{"NullPointerOriginTest"}, NoDiskCache: true})
	wantTypes := map[string]string{
		"projectException": "NullPointerException",
		"nullDereference":  "System.NullPointerException",
	}
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			wantType, selected := wantTypes[result.MethodName]
			if !selected {
				t.Errorf("unexpected result: %+v", result)
				continue
			}
			delete(wantTypes, result.MethodName)
			if result.Status != "fail" || result.Problem == nil ||
				result.Problem.Type != wantType ||
				result.Problem.ResultMessage() != "Attempt to de-reference a null object" {
				t.Errorf("%s: got %s %+v, want %s: Attempt to de-reference a null object",
					result.MethodName, result.Status, result.Problem, wantType)
			}
		}
	}
	for method := range wantTypes {
		t.Errorf("missing result for %s", method)
	}
}

func readNullDereferenceTSV(t *testing.T, path, header string) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(rows) == 0 || strings.Join(rows[0], "\t") != header {
		t.Fatalf("%s: unexpected TSV header", path)
	}
	return rows[1:]
}
