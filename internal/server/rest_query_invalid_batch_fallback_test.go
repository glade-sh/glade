package server

import "testing"

func TestRESTQueryBatchHeaderOverridesInvalidURLSize(t *testing.T) {
	h := restQueryFixture(t, 201)
	firstPage := func(t *testing.T, query string) restQueryPage {
		t.Helper()
		path := restQueryPath("67.0", "query", query) + "&batchSize=invalid"
		return readRESTQueryPage(t, restQueryRequest(h, path, "batchSize=200"))
	}
	t.Run("one record", func(t *testing.T) {
		page := firstPage(t, restPaginationSOQL+" LIMIT 1")
		checkRESTQueryPage(t, page, 1, 1, "Glade pagination 0000", "Glade pagination 0000", "")
	})
	t.Run("headerless continuation", func(t *testing.T) {
		page := firstPage(t, restPaginationSOQL)
		checkRESTQueryPage(t, page, 201, 200, "Glade pagination 0000", "Glade pagination 0199", "/services/data/v67.0/query/")
		last := readRESTQueryPage(t, restQueryRequest(h, page.NextRecordsURL, ""))
		checkRESTQueryPage(t, last, 201, 1, "Glade pagination 0200", "Glade pagination 0200", "")
	})
}
