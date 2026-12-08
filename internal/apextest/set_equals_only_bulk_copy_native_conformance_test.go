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

func TestSetEqualsOnlyBulkCopyNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "set-equals-only-bulk-copy")
	classes := map[string]string{}
	for _, name := range []string{"BulkSetProjection", "SetEmailObservation", "VersionProbe21507d1fd4b0"} {
		classes[name] = readCapturedApex(t, filepath.Join(dir, name+".cls"))
	}
	replayTier2SavedAssertions(t, filepath.Join(dir, "org.tsv"), classes, 6)
}

func readCapturedApex(t *testing.T, path string) string {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

// Replay the assertion transport from the oracle, comparing the JSON data
// without depending on map serialization order.
func replayTier2SavedAssertions(t *testing.T, path string, classes map[string]string, count int) map[string]bool {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != count+1 || strings.Join(rows[0], "\t") != "id\tapi\troute\tchannel\tentry\tobservation_json" {
		t.Fatalf("incomplete native fixture %s", path)
	}
	seen := make(map[string]bool, count)
	for _, row := range rows[1:] {
		key := row[1] + "/" + row[4]
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			class, method, ok := strings.Cut(row[4], ".")
			if row[2] != "istest" || row[3] != "exception" || !ok || classes[class] == "" {
				t.Fatalf("invalid native test entry %s", row[4])
			}
			var observations []struct {
				Type    string `json:"exception_type"`
				Message string `json:"message"`
				Method  string `json:"method"`
				Status  string `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[5]), &observations); err != nil || len(observations) != 1 {
				t.Fatalf("invalid native assertion: %s", row[5])
			}
			want := observations[0]
			jsonStart := strings.IndexByte(want.Message, '{')
			if want.Type != "System.AssertException" || want.Status != "fail" || want.Method != method ||
				!strings.HasPrefix(want.Message, "Assertion Failed: ") || jsonStart < 0 {
				t.Fatalf("invalid native assertion: %+v", want)
			}
			index := nativeBoundaryIndex(t, row[1], classes, nil)
			report := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result, got %+v", report.Summary())
			}
			problem := report.Suites[0].Cases[0].Problem
			prefix := want.Message[:jsonStart]
			if problem == nil || problem.Type != want.Type || !strings.HasPrefix(problem.Message, prefix) {
				t.Fatalf("missing assertion transport %q, got %+v", prefix, problem)
			}
			var actual, expected map[string]any
			payload := strings.TrimPrefix(problem.Message, prefix)
			if json.Unmarshal([]byte(want.Message[jsonStart:]), &expected) != nil || json.Unmarshal([]byte(payload), &actual) != nil {
				t.Fatalf("invalid assertion payload: native %s; Glade %s", want.Message[jsonStart:], payload)
			}
			if !reflect.DeepEqual(actual, expected) {
				t.Fatalf("native %s; Glade %s", want.Message[jsonStart:], payload)
			}
		})
	}
	return seen
}
