package apextest

import "testing"

func TestFlowRefireMessageNativeProject(t *testing.T) {
	runFlowRefireNativeRows(t, "testdata/conformance/flow_followups_refire_message")
}
