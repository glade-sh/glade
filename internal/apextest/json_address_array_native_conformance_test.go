package apextest

import "testing"

func TestJSONAddressNestedArrayNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/json_system_address/nested-arrays")
}
