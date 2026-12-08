package apextest

import "testing"

func TestSystemCustomHashProjectNativeConformance(t *testing.T) {
	replaySavedProjectNativeRows(t, "system-custom-hash/grid")
}
