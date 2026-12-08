package apextest

import "testing"

func TestCustomMetadataGetInstanceProjectNativeConformance(t *testing.T) {
	replaySavedProjectNativeRows(t, "custom-metadata-get-instance-version")
}
