package apextest

import "testing"

func TestCompositeListHashNativeConformance(t *testing.T) {
	replaySystemHashNeighbor(t, "35", "dispatch", "G5ReedHash", "G5ThornHash")
}
