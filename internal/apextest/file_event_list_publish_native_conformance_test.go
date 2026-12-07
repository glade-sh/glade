package apextest

import "testing"

func TestFileEventListPublishNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/event_publish_unknown/file-event-lists")
}
