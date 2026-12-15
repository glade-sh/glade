package vm

import "testing"

func TestAssignmentSaveVMStandardControllerNamedAPIRoutes(t *testing.T) {
	testAssignmentSaveVMAPIRoutes(t, "assignment_save_controller_routes", "istest")
}

func TestAssignmentSaveVMStandardControllerNamedAdditionalAPIRoutes(t *testing.T) {
	const fixture = "assignment_save_controller_routes"
	testAssignmentSaveVMAPIVersions(t, fixture, assignmentSaveVMAdditionalAPIs(t, fixture, "istest"), "istest")
}
