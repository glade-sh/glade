package apextest

import "testing"

func TestFlowLookupFaultLabelNativeConformance(t *testing.T) {
	replaySavedProjectNativeRows(t, "flow-lookup-fault-label")
}
