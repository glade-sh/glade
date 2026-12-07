package apextest

import "testing"

func TestAnonymousPaginationAccessLevelNativeConformance(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/pagination-cursor-construction/anonymous-access-level")
}
