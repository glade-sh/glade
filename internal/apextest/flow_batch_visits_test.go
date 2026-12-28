package apextest

import "testing"

// NATIVE flow_batch_visits/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
func TestFlowBatchVisitsNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_batch_visits", "62.0") })
}
