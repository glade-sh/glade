package apextest

import "testing"

// A reduction order inserted against a Draft original: the status-rule text
// ends in ": Order ID" in anonymous Apex and has no suffix in a named test.
func TestReductionOrderDraftSuffixNativeConformance(t *testing.T) {
	compareRouteRows(t, "reduction_order_draft_suffix", []string{"62.0", "67.0"})
}
