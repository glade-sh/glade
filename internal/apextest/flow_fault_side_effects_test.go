package apextest

import "testing"

// Flow saves and their side effects: the Ids a created collection receives,
// fault connectors after a refused row, a parent update a trigger refuses or
// ends with an exception, failed actions and email logs, and self-updates.
//
// NATIVE flow_fault_side_effects/org.tsv istest 50.0 62.0 67.0 68.0.
func TestFlowFaultSideEffectsNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_fault_side_effects", "62.0") })
}
