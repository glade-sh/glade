package apextest

import "testing"

// Send Custom Notification checks its inputs in a test too. A wrong one is the fault of the
// element: it refuses the save, or the fault path has the text. A valid one costs nothing,
// and the flow goes on. NATIVE flow_notification/org.tsv istest 62.0.
func TestFlowNotificationNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_notification")
}
