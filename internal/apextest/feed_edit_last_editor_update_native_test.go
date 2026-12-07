package apextest

import "testing"

func TestFeedLastEditorUpdateNativeConformance(t *testing.T) {
	replayTier2LookupCapture(t, "nulls_order_feed_edits_lookup", "feed-edit-last-editor-update", "force-app/main/default/classes", "NullCore62")
}
