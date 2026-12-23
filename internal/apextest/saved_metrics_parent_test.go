package apextest

import (
	"testing"
)

func TestSavedMetricsParentNative(t *testing.T) {
	testHistoricalLookupTraces(t, "metrics-parent/org.tsv", []string{"OrgMetric_LatestOrgMetricScanSummaryId"}, 62, 67, 68)
}
