package apextest

import "testing"

func TestPrivateSetupVisibilityNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "private_setup_visibility", "PrivateSetupVisibilityTest", nativeAPIs50Through68(), 1)
}
