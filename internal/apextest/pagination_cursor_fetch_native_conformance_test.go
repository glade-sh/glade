package apextest

import "testing"

// Saved Apex tests replay pagination cursor fetch accounting and liveness
// after deletion using the captured observations in org.tsv.
func TestPaginationCursorFetchNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "pagination_cursor_fetch", "PaginationCursorFetchTest", []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}, 2)
}
