package apextest

import "testing"

func TestTriggerStatusCodeFieldsNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "trigger_status_code_fields", "GladeStatusCodeProbeTest", "62.0", "67.0")
}
