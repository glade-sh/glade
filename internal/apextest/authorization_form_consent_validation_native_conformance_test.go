package apextest

import "testing"

func TestAuthorizationFormConsentValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "authorization-form-consent-validation")
}
