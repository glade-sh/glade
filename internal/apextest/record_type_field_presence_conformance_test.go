package apextest

import "testing"

// Native observations: testdata/conformance/record_type_field_presence/org.tsv.
// RecordTypeId exists only on objects with record types. Getting or setting
// the absent field raises SObjectException. Active types require a grant.
func TestRecordTypeFieldPresenceNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "record_type_field_presence", "RtPresenceProbeTest", "50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0")
}
