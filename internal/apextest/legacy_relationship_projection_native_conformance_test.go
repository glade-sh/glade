package apextest

import "testing"

func TestLegacyTaskChildRelationshipNativeConformance(t *testing.T) {
	replaySavedProjectNativeRows(t, "task-account-child-relationship/grid")
}

func TestLegacySOSLContactParentNativeConformance(t *testing.T) {
	replaySavedProjectNativeRows(t, "sosl-contact-parent-selection/grid")
}
