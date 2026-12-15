package apextest

import "testing"

func TestAssignmentSaveStandardControllerNativeConformanceAPIRoutes(t *testing.T) {
	testAssignmentSaveNativeAPIRoutes(t, "testdata/conformance/assignment_save_controller_routes", "named_istest")
}

func TestAssignmentSaveStandardControllerNativeAdditionalAPIRoutes(t *testing.T) {
	const fixture = "testdata/conformance/assignment_save_controller_routes"
	testAssignmentSaveNativeAPIs(t, fixture, assignmentSaveAdditionalAPIs(t, fixture, "istest"), "", "named_istest")
}
