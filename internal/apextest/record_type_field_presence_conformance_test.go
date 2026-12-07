package apextest

import "testing"

// Native observations: testdata/conformance/record_type_field_presence/org.tsv.
// RecordTypeId exists only on objects with record types. Getting or setting
// the absent field raises SObjectException. Active types require a grant.
func TestRecordTypeFieldPresenceNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "record_type_field_presence", "RtPresenceProbeTest", "62.0", "67.0", "68.0")
}
