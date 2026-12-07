package apextest

import "testing"

func TestLocationVisitorAddressValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "location-visitor-address-validation")
}
