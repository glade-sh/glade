package gladecli

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestIterableInstanceofTransientAnonymousNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/conformance/iterable-instanceof-diagnostic/anonymous-transient-subtype"
	for _, row := range readNeighborCompilerRows(t, dir, 9) {
		t.Run(row.api, func(t *testing.T) {
			code, stderr := runNeighborAnonymous(t, row.api, dir, "042.apex", "")
			assertNeighborAnonymousDiagnostic(t, row, code, stderr)
		})
	}
}

func TestCompoundIterableInstanceofTransientAnonymousNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/conformance/iterable-instanceof-diagnostic/review-positions"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, row := range rows[1:] {
		if row[0] != "compound-transient" || row[2] != "anonymous" {
			continue
		}
		count++
		t.Run(row[1], func(t *testing.T) {
			code, stderr := runNeighborAnonymous(t, row[1], dir, "compound-transient.apex", "")
			if row[5] == "compiled" {
				if code != 0 {
					t.Fatalf("native compiled, exec exit=%d stderr=%q", code, stderr)
				}
				return
			}
			line, lineErr := strconv.Atoi(row[3])
			column, columnErr := strconv.Atoi(row[4])
			if lineErr != nil || columnErr != nil {
				t.Fatalf("invalid native position: %q", row)
			}
			assertNeighborAnonymousDiagnostic(t, neighborCompilerRow{line: line, column: column, message: row[5]}, code, stderr)
		})
	}
	if count != 4 {
		t.Errorf("native rows=%d, want 4", count)
	}
}
