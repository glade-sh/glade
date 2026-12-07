package apextest

import "testing"

func TestNeighborG2ChildQueryDepthNativeConformance(t *testing.T) {
	replayNeighborG2SOQL(t, "soql_child_depth_levels", "neighbor-g2-36")
}
