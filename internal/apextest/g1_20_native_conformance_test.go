package apextest

import "testing"

func TestEventPublishConcreteListNativeConformance(t *testing.T) {
	runListNeighborNativeConformance(t, "event_publish_unknown/neighbor_g1_20", "Juniper20CaseListTest")
}
