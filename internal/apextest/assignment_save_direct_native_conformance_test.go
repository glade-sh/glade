package apextest

import "testing"

func TestAssignmentSaveNativeConformanceAPIRoutes62Direct(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveFixture, "62.0", assignmentSaveDirectRoutes)
}

func TestAssignmentSaveNativeConformanceAPIRoutes67Direct(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveFixture, "67.0", assignmentSaveDirectRoutes)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes62Direct(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveUserFixture, "62.0", assignmentSaveDirectRoutes)
}

func TestAssignmentSaveUserModeNativeConformanceAPIRoutes67Direct(t *testing.T) {
	testAssignmentSaveNativeAPI(t, assignmentSaveUserFixture, "67.0", assignmentSaveDirectRoutes)
}
