package apextest

import "testing"

func TestJSONAddressArrayPositionNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/json-address-invalid-root-diagnostics/array-positions")
}
