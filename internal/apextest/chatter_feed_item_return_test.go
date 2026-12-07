package apextest

import "testing"

func TestChatterFeedItemReturnNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "chatter_feed_item_return", "FeedElementTypeProbe", []string{"62.0", "67.0", "68.0"}, 3)
}
