package apextest

import "testing"

func TestSignedIndexIncrementNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/final_collection_increment/signed-index")
}
