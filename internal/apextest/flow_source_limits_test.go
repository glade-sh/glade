package apextest

import "testing"

// NATIVE flow_source_limits/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
func TestFlowSourceLimitsNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_source_limits", "62.0") })
}
