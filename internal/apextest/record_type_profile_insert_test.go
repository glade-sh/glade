package apextest

import (
	"path/filepath"
	"testing"
)

// The API 67 profile rows in conformance/record_type_visibility/org.tsv
// capture assigned insert success and INVALID_CROSS_REFERENCE_KEY for an
// active unassigned type. Exercise the same ID with two profiles.
func TestRecordTypeProfileInsert(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join("testdata", "record_type_profile_insert"), root, "67.0")
	index := loadTestIndex(t, root)
	for _, method := range []string{"statementInsert", "databaseInsert"} {
		t.Run(method, func(t *testing.T) {
			report := Run(index, Options{SelectedClasses: []string{"ProbeItemInsertTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if summary := report.Summary(); summary.Total != 1 {
				t.Fatalf("selected %d cases", summary.Total)
			} else if summary.Passed != 1 {
				t.Fatalf("%s: %+v", method, report.Suites[0].Cases[0].Problem)
			}
		})
	}
}
