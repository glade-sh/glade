package apextest

import "testing"

func TestUserContactProfileValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "user-contact-profile-validation")
}
