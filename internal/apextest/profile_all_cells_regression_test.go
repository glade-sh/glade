package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// At APIs 62.0 and 67.0 the repeated LIMIT probes captured differing rows
// at matching API, route, and scratch configuration.
func TestProfileEveryLimitCellHasVariableNativeObservation(t *testing.T) {
	capture := setupRenderingCaptures[0]
	rows := readSetupRenderingCaptures(t, capture)
	f, err := os.Open(filepath.Join("testdata", "conformance", "profile_limit_recheck", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	captures, err := reader.ReadAll()
	if err != nil || len(captures) == 0 || strings.Join(captures[0], ",") != "source_api,configuration,route,case_id,repetition,observation" {
		t.Fatalf("invalid Profile limit recapture: %v", err)
	}
	repetitions := map[string]map[string]bool{}
	for _, row := range captures[1:] {
		if len(row) != 6 || (row[0] != "62.0" && row[0] != "67.0") || row[3] != "limited" || !json.Valid([]byte(row[5])) {
			t.Fatalf("invalid Profile recapture row: %v", row)
		}
		key := strings.Join(row[:4], "/")
		if repetitions[key] == nil {
			repetitions[key] = map[string]bool{}
		}
		if repetitions[key][row[4]] {
			t.Fatalf("%s: duplicate repetition %s", key, row[4])
		}
		repetitions[key][row[4]] = true
	}
	if len(repetitions) != 12 {
		t.Fatalf("repeated Profile cells = %d, want 12", len(repetitions))
	}
	variables := 0
	for _, row := range rows {
		if row[3] != "limited" || (row[0] != "62.0" && row[0] != "67.0") {
			continue
		}
		seen := repetitions[strings.Join(row[:4], "/")]
		if len(seen) != 3 || !seen["1"] || !seen["2"] || !seen["3"] {
			t.Fatalf("%v: incomplete repetitions: %v", row[:4], seen)
		}
		var original any
		if err := json.Unmarshal([]byte(row[4]), &original); err != nil {
			t.Fatal(err)
		}
		if assertVariableProfileObservation(t, row, rows, original) {
			variables++
		}
	}
	if variables != 12 {
		t.Fatalf("Profile cells proved variable = %d, want 12", variables)
	}
}
