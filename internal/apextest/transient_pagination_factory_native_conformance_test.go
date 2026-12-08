package apextest

import "testing"

func TestTransientPaginationFactoryNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/pagination-cursor-construction/transient")
}
