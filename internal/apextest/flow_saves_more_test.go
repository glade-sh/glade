package apextest

import "testing"

// NATIVE direct saves and invocable lookup deletes testdata/conformance/flow_saves_more/org.tsv:2-39 anonymous 50.0 through 68.0
func TestFlowSavesMoreNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_saves_more") })
}
