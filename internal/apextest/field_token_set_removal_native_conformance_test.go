package apextest

import "testing"

func TestFieldTokenSetRemovalNativeConformance(t *testing.T) {
	replaySavedProjectNativeRows(t, "field_token_set_removal")
}
