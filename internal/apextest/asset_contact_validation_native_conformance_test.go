package apextest

import "testing"

func TestAssetContactValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "asset-contact-validation")
}
