package apextest

import "testing"

// NATIVE flow_batch_faults/org.tsv:2-13 istest 50.0 62.0 67.0 68.0.
// Compare the action sizes, stored rows, indexed errors and update cycles.
func TestFlowBatchFaultsNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_batch_faults", "68.0") })
}

// NATIVE flow_caller_read/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
func TestFlowCallerReadNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_caller_read", "68.0") })
}
