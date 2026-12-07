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

func TestFieldsDynamicErrorPunctuationNativeConformance(t *testing.T) {
	replaySavedSOQLOracle(t, "fields-dynamic-error-punctuation", "org.tsv",
		map[string]string{"sweep-f0566d9a365734e7": "Gatef0566d9a365734e7.cls"}, nativeAPIs50Through68(), nil)
}

type savedSOQLObservation struct {
	ExceptionType string   `json:"exception_type"`
	Message       string   `json:"message"`
	Method        string   `json:"method"`
	Status        string   `json:"status"`
	Debug         []string `json:"debug"`
}

func nativeAPIs50Through68() []string {
	apis := make([]string, 0, 19)
	for api := 50; api <= 68; api++ {
		apis = append(apis, fmt.Sprintf("%d.0", api))
	}
	return apis
}

func replaySavedSOQLOracle(t *testing.T, family, table string, files map[string]string, apis []string, compareDebug func(*testing.T, string, []string, []string)) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	f, err := os.Open(filepath.Join(dir, table))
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
	if len(rows) != 1+len(files)*len(apis) || !slices.Equal(rows[0], []string{"id", "api", "route", "observation"}) {
		t.Fatal("incomplete native matrix")
	}
	seen := make(map[[2]string]bool)
	for _, row := range rows[1:] {
		id, api, route := row[0], row[1], row[2]
		file, known := files[id]
		key := [2]string{id, api}
		if !known || route != "istest" || !slices.Contains(apis, api) || seen[key] {
			t.Fatalf("unexpected native row %q", row)
		}
		seen[key] = true
		var observations []savedSOQLObservation
		if err := json.Unmarshal([]byte(row[3]), &observations); err != nil || len(observations) != 1 {
			t.Fatalf("invalid native observation %q: %v", row[3], err)
		}
		want := observations[0]
		t.Run(id+"/"+api, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			path := filepath.Join(root, "force-app/main/default/classes", filepath.Base(file))
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			class := strings.TrimSuffix(filepath.Base(file), ".cls")
			var debug []string
			report := Run(loadTestIndex(t, root), Options{
				NoDiskCache:     true,
				Parallelism:     1,
				SelectedClasses: []string{class},
				SelectedMethod:  want.Method,
				debugSink:       func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one selected test, got %+v", report)
			}
			result := report.Suites[0].Cases[0]
			got := savedSOQLObservation{Method: result.MethodName, Status: string(result.Status)}
			if result.Problem != nil {
				got.ExceptionType, got.Message = result.Problem.Type, result.Problem.ResultMessage()
			}
			if got.Status != want.Status || got.Method != want.Method || got.ExceptionType != want.ExceptionType || got.Message != want.Message {
				t.Fatalf("native %+v, Glade %+v", want, got)
			}
			if compareDebug != nil {
				compareDebug(t, id, want.Debug, debug)
			}
		})
	}
}
