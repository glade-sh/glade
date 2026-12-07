package apextest

import "testing"

func TestSharedInstancePartialInsertNativeConformance(t *testing.T) {
	runPartialInsertTriggerInputCapture(t, "shared_instance", "sharedProbe")
}
