package apextest

import "testing"

// TestFlowWorkLeftNativeConformance leaves work of flows in a test: the
// asynchronous and the scheduled paths of record-triggered flows and paused
// interviews never run, at Test.stopTest or at the end of the test.
//
// NATIVE flow work a test leaves testdata/conformance/flow-work-left/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestFlowWorkLeftNativeConformance(t *testing.T) {
	nativeJobRows{set: "flow-work-left", versions: 4}.check(t)
}

// TestFlowWorkEventsNativeConformance leaves platform events with a flow that
// they trigger. The flow runs at Test.stopTest and when the test delivers the
// events, not at the end of the test.
//
// NATIVE event flows a test leaves testdata/conformance/flow-work-events/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestFlowWorkEventsNativeConformance(t *testing.T) {
	nativeJobRows{set: "flow-work-events", versions: 4}.check(t)
}

// TestFlowEventStaticsNativeConformance reads static variables around events
// that start a flow: the flow starts with fresh ones, and the test goes on
// with those that the flow has left.
//
// NATIVE static variables of event flows testdata/conformance/flow-event-statics/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestFlowEventStaticsNativeConformance(t *testing.T) {
	nativeJobRows{set: "flow-event-statics", versions: 4}.check(t)
}
