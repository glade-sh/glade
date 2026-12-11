package apextest

import "testing"

func TestSetupObjectReadNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "setup_object_read", "MeadowSetupProbeTest", nativeAPIs50Through68()...)
}

func TestSetupObjectDirectReadNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "setup_object_direct_read", "MeadowDirectProbeTest", "62.0", "67.0")
}
