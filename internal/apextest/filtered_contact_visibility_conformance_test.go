package apextest

import "testing"

func TestFilteredContactVisibilityNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "filtered_contact_visibility", "FilteredContactTest", []string{"62.0", "67.0", "68.0"}, 2)
}
