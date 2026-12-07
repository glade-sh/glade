package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestBaseURLRemovalDiagnosticNativeConformance(t *testing.T) {
	testPlatformVersionNativeRows(t, "base-url-removal-diagnostic", 19, 59)
}

func TestPaginationCursorConstructionNativeConformance(t *testing.T) {
	testPlatformVersionNativeRows(t, "pagination-cursor-construction", 19, 0)
}

func TestPaginationCursorFetchSurfaceNativeConformance(t *testing.T) {
	testPlatformVersionNativeRows(t, "pagination-cursor-fetch-surface", 56, 0)
}

func testPlatformVersionNativeRows(t *testing.T, family string, rowCount, removal int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	cases := readPlatformVersionTSV(t, dir, "cases.tsv")
	switch strings.Join(cases[0], "\t") {
	case "id\troute\tfile\tapi", "id\troute\tfile\tmethod\tapi":
	default:
		t.Fatalf("invalid case header for %s", family)
	}
	rows := readPlatformVersionTSV(t, dir, "org.tsv")
	if len(rows) != rowCount+1 || strings.Join(rows[0], "\t") != "id\tapi\troute\tobservation" {
		t.Fatalf("invalid native rows for %s", family)
	}
	type sourceCase struct {
		file, method string
	}
	remaining := make(map[[2]string]sourceCase)
	for _, row := range cases[1:] {
		id, route, file := row[0], row[1], row[2]
		if route != "istest" {
			t.Fatalf("unexpected case route %q", route)
		}
		method := "probe"
		if len(row) == 5 {
			method = row[3]
			if _, name, qualified := strings.Cut(method, "."); qualified {
				method = name
			}
		}
		for _, api := range strings.Fields(row[len(row)-1]) {
			key := [2]string{id, api}
			if _, exists := remaining[key]; exists {
				t.Fatalf("duplicate case %v", key)
			}
			remaining[key] = sourceCase{file, method}
		}
	}

	seenBoundary := make(map[string]string)
	for _, row := range rows[1:] {
		id, api, route, observation := row[0], row[1], row[2], row[3]
		key := [2]string{id, api}
		probe, ok := remaining[key]
		if !ok {
			t.Fatalf("unlisted or duplicate native row %v", key)
		}
		delete(remaining, key)
		seenBoundary[api] = route
		t.Run(id+"/"+api, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, probe.file))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			file := filepath.Join(root, "force-app", "main", "default", "classes", probe.file)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, file, string(source))
			writeFile(t, file+"-meta.xml", `<ApexClass><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			class := strings.TrimSuffix(probe.file, ".cls")
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: probe.method,
				Parallelism: 1, NoDiskCache: true,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected exactly one saved test result: %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0]
			if got.ClassName != class || got.MethodName != probe.method || got.Problem == nil {
				t.Fatalf("unexpected saved test result: %+v", got)
			}
			switch route {
			case "istest":
				checkPlatformVersionTestOutcome(t, got, observation)
			case "test-deploy":
				var want struct {
					Success      bool
					Line, Column int
					Message      string
				}
				if err := json.Unmarshal([]byte(observation), &want); err != nil || want.Success || want.Line < 1 || want.Column < 1 || want.Message == "" {
					t.Fatalf("invalid native deployment outcome %q: %v", observation, err)
				}
				prefix := fmt.Sprintf("%s:%d:%d: ", file, want.Line, want.Column)
				location, found := strings.CutPrefix(got.Problem.Message, prefix)
				code, message, hasCode := strings.Cut(location, ": ")
				if got.Status != testreport.StatusCompileError || !found || !hasCode || !strings.HasPrefix(code, "GLADE") || message != want.Message {
					t.Fatalf("native deployment error at %d:%d %q, got %s %q", want.Line, want.Column, want.Message, got.Status, got.Problem.Message)
				}
			default:
				t.Fatalf("unexpected native route %q", route)
			}
		})
	}
	if len(remaining) != 0 {
		t.Fatalf("missing %d captured rows", len(remaining))
	}
	if removal != 0 {
		last := fmt.Sprintf("%d.0", removal-1)
		exact := fmt.Sprintf("%d.0", removal)
		if seenBoundary[last] != "istest" || seenBoundary[exact] != "test-deploy" {
			t.Fatalf("missing native transition at API %s and %s", last, exact)
		}
	}
}

func readPlatformVersionTSV(t *testing.T, dir, name string) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("invalid fixture %s: %v", name, err)
	}
	return rows
}

func checkPlatformVersionTestOutcome(t *testing.T, got testreport.Case, observation string) {
	t.Helper()
	var want []struct {
		ExceptionType   string `json:"exception_type"`
		Message, Method string
		Status          testreport.Status
	}
	if err := json.Unmarshal([]byte(observation), &want); err != nil || len(want) != 1 {
		t.Fatalf("invalid native test outcome %q: %v", observation, err)
	}
	expected := want[0]
	if got.Status != expected.Status || got.MethodName != expected.Method || got.Problem.Type != expected.ExceptionType {
		t.Fatalf("native %s/%s %q, Glade %s/%s %q", expected.Status, expected.ExceptionType, expected.Message, got.Status, got.Problem.Type, got.Problem.Message)
	}
	actual := got.Problem.ResultMessage()
	prefix := "Assertion Failed: OBSERVED|" + expected.Method + "|"
	if nativeJSON, observed := strings.CutPrefix(expected.Message, prefix); observed {
		gladeJSON, found := strings.CutPrefix(actual, prefix)
		var nativeValue, gladeValue any
		if found && json.Unmarshal([]byte(nativeJSON), &nativeValue) == nil && json.Unmarshal([]byte(gladeJSON), &gladeValue) == nil && reflect.DeepEqual(nativeValue, gladeValue) {
			return
		}
	} else if actual == expected.Message {
		return
	}
	t.Fatalf("native %q, Glade %q", expected.Message, actual)
}
