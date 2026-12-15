package apextest

import "testing"

// VisualforceException thrown out of a test method, and PageReference
// getContent on a failing page caught, rethrown and wrapped; in a named test
// and in anonymous Apex.
func TestVisualforceExceptionTestRoutesNativeConformance(t *testing.T) {
	compareRouteRows(t, "visualforce_exception_test_routes", []string{"62.0", "67.0"})
}
