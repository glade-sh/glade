package dml

const orgMetricObject materializedDMLObject = "OrgMetric"
const orgMetricScanSummaryObject materializedDMLObject = "OrgMetricScanSummary"

// SavedLoadedInsertCaptured reports the source APIs of the captured saved
// metric insert rows.
func SavedLoadedInsertCaptured(api string) bool {
	switch api {
	case "62.0", "67.0", "68.0":
		return true
	}
	return false
}
