package apextest

import "testing"

// Native rows: testdata/native-capture/standard_contact_ext_upsert/org.tsv.
func TestStandardContactExtUpsertNativeConformance(t *testing.T) {
	runStandardExtUpsertNativeConformance(t, "standard_contact_ext_upsert")
}
