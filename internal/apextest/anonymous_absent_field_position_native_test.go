package apextest

import "testing"

// Anonymous Apex reports a field that the org shape or the API lacks at the
// name of the field, for writes, reads, safe navigation and constructors.
// NATIVE anonymous_absent_field_position/org.tsv, positions.tsv anonymous 50.0, 58.0, 62.0, 64.0, 66.0-68.0
func TestAnonymousAbsentFieldPositionNativeConformance(t *testing.T) {
	compareRouteRows(t, "anonymous_absent_field_position", []string{"50.0", "58.0", "62.0", "64.0", "66.0", "67.0", "68.0"})
}
