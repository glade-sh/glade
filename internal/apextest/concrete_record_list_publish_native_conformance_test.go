package apextest

import "testing"

func TestConcreteRecordListPublishNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/event_publish_unknown/concrete-record-lists")
}
