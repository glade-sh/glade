package apextest

import "testing"

func TestContactDisplayProjectionNativeConformance(t *testing.T) {
	runObservationNativeConformance(t, "contact_display_projection", "ContactDisplayTest", []string{"isTest", "anonymous"}, "62.0", "67.0", "68.0")
}
