package apextest

import "testing"

func TestDirectNullHashNativeConformance(t *testing.T) {
	replaySystemHashNeighbor(t, "37", "globalAndNull", "G5GlobalHash", "G5NullHash")
}
