package apextest

import (
	"testing"
)

func TestSavedRequestInfoParentNative(t *testing.T) {
	testHistoricalLookupTraces(t, "request-info-parent/org.tsv", []string{
		"DevopsRequestInfo_ParentRequestInfoId",
	}, 64, 65, 66, 67, 68)
}
