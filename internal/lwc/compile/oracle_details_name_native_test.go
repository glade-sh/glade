package compile

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOracleDetailsNameNativeConformance(t *testing.T) {
	// Native deploy accepts every captured version, with no boundary in 50–68.
	replayOracleFamily(t, "lwc-details-name-gate", "detailsName", 19)
}

func TestOracleDetailsNameOriginalBoundary(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "oracle", "lwc-details-name-gate", "glade.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("invalid baseline table: %d rows: %v", len(rows), err)
	}
	for version := 50; version <= 68; version++ {
		row := rows[version-49]
		var obs oracleObservation
		if row[1] != fmt.Sprintf("%d.0", version) || row[2] != "module-compile" || json.Unmarshal([]byte(row[3]), &obs) != nil {
			t.Fatalf("invalid baseline row %v", row)
		}
		if obs.Success != (version >= 67) {
			t.Fatalf("API %d baseline success = %t", version, obs.Success)
		}
		if !obs.Success {
			if len(obs.Errors) != 1 {
				t.Fatalf("API %d errors = %v", version, obs.Errors)
			}
			want := "name is not valid attribute for details before API version 67.0"
			if version < 58 {
				want = "unsupported LWC source API version"
			}
			if !strings.Contains(obs.Errors[0].Message, want) {
				t.Fatalf("API %d error = %q", version, obs.Errors[0].Message)
			}
		}
	}
}
