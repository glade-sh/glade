package apextest

import "testing"

func TestMapPutAllUnsavedNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "map_putall_unsaved", "UnsavedMapProbeTest", "62.0", "67.0")
}
