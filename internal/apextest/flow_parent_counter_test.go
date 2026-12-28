package apextest

import "testing"

// Get Records and Update Records run once for all the interviews of a batch:
// a parent counter ends at 1 after three children, and the second batch of 201
// reads the first batch's write.
//
// NATIVE flow_parent_counter/org.tsv istest 50.0 62.0 67.0 68.0.
func TestFlowParentCounterNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_parent_counter", "62.0") })
}
