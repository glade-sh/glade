package apextest

import "testing"

func TestChangeEventListPublishNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/event_publish_unknown/change-event-lists")
}
