package apextest

import "testing"

func TestLeadLastTransferQueryVersionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/standard_field_supplement_routes/tier2-lasttransfer"
	const class = "VersionProbef291caaf83c0"
	sources := readVersionOracleClasses(t, fixture, class)
	originalRows := readVersionOracleRows(t, fixture+"/org.tsv", 6)
	if len(originalRows) != 1 {
		t.Fatalf("native original rows = %d, want 1", len(originalRows))
	}
	original := originalRows[0]
	t.Run(original[1], func(t *testing.T) {
		requireVersionOracleSavedObservation(t, original[1], original[4], original[5], sources)
	})
	checked := 0
	for _, row := range readVersionOracleRows(t, fixture+"/controls.tsv", 4) {
		// The repeated API 68 native rows use the same source as the original.
		if row[0] != original[0] || row[1] == original[1] {
			continue
		}
		checked++
		t.Run(row[1], func(t *testing.T) {
			requireVersionOracleSavedObservation(t, row[1], class+".probe", row[3], sources)
		})
	}
	if checked != 8 {
		t.Fatalf("native boundary rows = %d, want 8", checked)
	}
}
