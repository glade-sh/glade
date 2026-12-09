package apextest

import "testing"

func TestFlowRefireVersionsNativeProject(t *testing.T) {
	runFlowRefireNativeRows(t, "testdata/conformance/flow_followups_refire_versions")
}
