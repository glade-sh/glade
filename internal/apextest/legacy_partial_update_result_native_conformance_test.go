package apextest

import "testing"

func TestLegacyPartialUpdateResultNativeConformance(t *testing.T) {
	runReviewDMLNativeRows(t, "legacy_partial_update_result", 38)
}
