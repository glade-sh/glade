package apextest

import "testing"

// Native rows: pagination_cursor_fetch org.tsv. Saved-class @IsTest runs at
// APIs 66.0/67.0 record the pagination cursor fetch accounting (creation
// charges pagination counters by scope; each fetchPage charges the SOQL query
// and row budgets) and the post-creation delete liveness of fetchPage results.
// The same capture at 62.0 produced identical observations (RUN-FACTS.txt);
// its rows are not replayed because Glade's captured 62.0 availability
// surface admits only the chained fetchPage().getRecords() form, not the
// explicit fetch-result members the captured class uses.
func TestPaginationCursorFetchNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "pagination_cursor_fetch", "PaginationCursorFetchTest", []string{"66.0", "67.0"}, 2)
}
