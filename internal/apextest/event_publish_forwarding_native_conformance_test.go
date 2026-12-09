package apextest

import "testing"

func TestEventPublishForwardingNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "event_publish_forwarding", "EventForwardingProbeTest", conformanceAPIs50Through68()...)
}
