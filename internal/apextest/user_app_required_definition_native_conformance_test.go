package apextest

import "testing"

func TestUserAppRequiredDefinitionNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "user-app-required-definition")
}
