package apextest

import "testing"

func TestFlowRefireSubsetVersionsNativeProject(t *testing.T) {
	runFlowRefireNativeRows(t, "testdata/conformance/flow_followups_refire_subset_versions")
}
