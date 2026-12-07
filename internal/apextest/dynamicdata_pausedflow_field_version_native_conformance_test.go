package apextest

import (
	"encoding/csv"
	"encoding/json"
	"html"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDynamicDataPausedFlowFieldVersionNativeConformance(t *testing.T) {
	const remaining = "testdata/conformance/nulls_order_remaining_lookup"
	const fixture = remaining + "/tier2-pausedflow"
	originalSources := readVersionOracleClasses(t, remaining+"/force-app/main/default/classes", "NullCore62", "NullProbe62_01")
	originalRows := readVersionOracleRows(t, fixture+"/org.tsv", 6)
	if len(originalRows) != 2 {
		t.Fatalf("native original rows = %d, want 2", len(originalRows))
	}
	for _, row := range originalRows {
		t.Run("original/"+row[1], func(t *testing.T) {
			requireVersionOracleSavedObservation(t, row[1], row[4], row[5], originalSources)
		})
	}

	const isolation = "OracleDynamicDataFieldIsolation"
	controlSources := readVersionOracleClasses(t, fixture, isolation)
	checked := 0
	for _, row := range readVersionOracleRows(t, fixture+"/controls.tsv", 4) {
		// The original API 62 row reached parent setup. The isolated rows
		// establish field membership without needing any FlowInterview data.
		if row[0] != "dynamicdata-field-isolation" {
			continue
		}
		checked++
		t.Run("isolated/"+row[1], func(t *testing.T) {
			requireVersionOracleSavedObservation(t, row[1], isolation+".observe", row[3], controlSources)
		})
	}
	if checked != 19 {
		t.Fatalf("native isolated rows = %d, want 19", checked)
	}
}

func readVersionOracleRows(t *testing.T, path string, columns int) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = columns
	// Brief rows contain unquoted JSON, while runner archives TSV-quote it.
	reader.LazyQuotes = true
	if _, err := reader.Read(); err != nil {
		t.Fatalf("read %s header: %v", path, err)
	}
	var rows [][]string
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return rows
		}
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if row[2] != "istest" {
			t.Fatalf("unsupported native route: %q", row[2])
		}
		rows = append(rows, row)
	}
}

func readVersionOracleClasses(t *testing.T, folder string, classes ...string) map[string]string {
	t.Helper()
	sources := make(map[string]string, len(classes))
	for _, class := range classes {
		body, err := os.ReadFile(filepath.Join(folder, class+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		sources[class] = string(body)
	}
	return sources
}

func requireVersionOracleSavedObservation(t *testing.T, api, entry, nativeJSON string, classes map[string]string) {
	t.Helper()
	var observations []struct {
		Debug         []string `json:"debug"`
		ExceptionType string   `json:"exception_type"`
		Message       string   `json:"message"`
		Method        string   `json:"method"`
		Status        string   `json:"status"`
	}
	class, method, found := strings.Cut(entry, ".")
	if !found || classes[class] == "" {
		t.Fatalf("missing class or method for %q", entry)
	}
	if err := json.Unmarshal([]byte(nativeJSON), &observations); err != nil || len(observations) != 1 || observations[0].Method != method {
		t.Fatalf("invalid native observation for %s: %q (%v)", entry, nativeJSON, err)
	}
	want := observations[0]
	for i, line := range want.Debug {
		want.Debug[i] = html.UnescapeString(line)
	}
	index := nativeBoundaryIndex(t, api, classes, nil)
	var debug []string
	run := Run(index, Options{
		SelectedClasses: []string{class},
		SelectedMethod:  method,
		NoDiskCache:     true,
		Parallelism:     1,
		debugSink: func(_, _ string, lines []string) {
			debug = append(debug, lines...)
		},
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one result for %s, got %+v", entry, run.Summary())
	}
	got := run.Suites[0].Cases[0]
	var exceptionType, message string
	if got.Problem != nil {
		exceptionType, message = got.Problem.Type, got.Problem.ResultMessage()
	}
	if string(got.Status) != want.Status || exceptionType != want.ExceptionType || message != want.Message || !slices.Equal(debug, want.Debug) {
		t.Fatalf("Glade %s %s %q, debug %q; native %s %s %q, debug %q",
			got.Status, exceptionType, message, debug, want.Status, want.ExceptionType, want.Message, want.Debug)
	}
}
