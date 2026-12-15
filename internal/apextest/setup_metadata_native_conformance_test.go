package apextest

import "testing"

func TestSetupMetadataNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "setup_metadata", "SetupMetadataTest", nativeAPIs50Through68(), 3)
}
