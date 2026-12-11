package compile

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOracleStaticModuleNativeConformance(t *testing.T) {
	// The measured 65 and 66 rows pin the exact native API boundary at 66.
	replayOracleFamily(t, "lwc-static-module-diagnostic", "moduleAvailability", 19)
}

func TestOracleStaticModuleOriginalBoundary(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "oracle", "lwc-static-module-diagnostic", "glade.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 5 {
		t.Fatalf("invalid baseline table: %d rows: %v", len(rows), err)
	}
	for i, version := range []string{"58.0", "65.0", "66.0", "68.0"} {
		row := rows[i+1]
		var obs oracleObservation
		if row[1] != version || row[2] != "module-compile" || json.Unmarshal([]byte(row[3]), &obs) != nil {
			t.Fatalf("invalid baseline row %v", row)
		}
		if obs.Success != (i >= 2) {
			t.Fatalf("API %s baseline success = %t", version, obs.Success)
		}
		if i < 2 && (len(obs.Errors) != 1 || !strings.Contains(obs.Errors[0].Message, "requires API version 66.0 or later")) {
			t.Fatalf("API %s baseline errors = %v", version, obs.Errors)
		}
	}
}
