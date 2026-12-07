package apextest

import "testing"

func TestStandardSetFilterIDNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/standard-set-filter-id")
}
