package apextest

import "testing"

func TestCollectionReturnWindowNativeConformance(t *testing.T) {
	// Grid row anonfixture-8e10eebb4045b4d4f8b818e9 also captures the
	// static-field alias append at every API version from 50.0 through 68.0.
	runInnerTypeNativeConformance(t, "collection_return_window", "ReturnWindowProbeTest", "62.0", "67.0")
}
