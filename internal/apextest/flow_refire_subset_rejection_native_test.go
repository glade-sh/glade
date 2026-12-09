package apextest

import "testing"

func TestFlowRefireSubsetRejectionNativeProject(t *testing.T) {
	runFlowRefireNativeRows(t, "testdata/conformance/flow_followups_refire_subset_rejection")
}
