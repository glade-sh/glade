package apextest

import "testing"

func TestPaginationCursorDeletedPageNativeConformance(t *testing.T) {
	runReviewDMLNativeRows(t, "pagination_cursor_deleted_page", 21)
}
