package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOrderAccountRequiredNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "order-account-required")
}

func runStandardObjectValidationNativeConformance(t *testing.T, family string, metadata ...nativeBoundaryMetadata) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	read := func(name, header string) [][]string {
		t.Helper()
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		reader := csv.NewReader(f)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) < 2 || strings.Join(rows[0], ",") != header {
			t.Fatalf("invalid %s header or empty fixture", name)
		}
		return rows[1:]
	}
	sources := make(map[string]string)
	for _, row := range read("cases.tsv", "id,source") {
		sources[row[0]] = row[1]
	}
	for _, row := range read("org.tsv", "id,api,route,observation") {
		id, api, route, expected := row[0], row[1], row[2], row[3]
		t.Run(id+"/"+api, func(t *testing.T) {
			name := sources[id]
			if route != "istest" || name == "" {
				t.Fatalf("unknown source or route for %v", row)
			}
			source, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			class := strings.TrimSuffix(name, ".cls")
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class: string(source)}, nil, nil, metadata...)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: id, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved-test result: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil {
				t.Fatalf("missing observation: %+v", result)
			}
			_, observed, ok := strings.Cut(result.Problem.Message, "DML_OBSERVATION|")
			if !ok {
				t.Fatalf("missing observation: %+v", result.Problem)
			}
			var got, want map[string]any
			if err := json.Unmarshal([]byte(observed), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(expected), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native %s; Glade %s", expected, observed)
			}
		})
	}
}
