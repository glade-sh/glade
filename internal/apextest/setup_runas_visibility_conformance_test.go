package apextest

import "testing"

func TestSetupRunAsVisibilityNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "setup_runas_visibility", "SetupRunAsVisibilityTest", nativeAPIs50Through68(), 10)
}
