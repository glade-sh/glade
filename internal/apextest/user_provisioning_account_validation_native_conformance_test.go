package apextest

import "testing"

func TestUserProvisioningAccountValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "user-provisioning-account-validation")
}
