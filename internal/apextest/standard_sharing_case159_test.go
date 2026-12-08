package apextest

import "testing"

func TestStandardSharingCase159NativeConformance(t *testing.T) {
	runNativeObservationProject(t, "case159_sharing", "Case159SharingTest", nativeAPIs50Through68(), 2)
}
