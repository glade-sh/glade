package apextest

import "testing"

// TestSObjectJSON3ParentLabelNativeConformance replays the native parent label projections
// captured twice at API 50.0–68.0. See the fixture’s org.tsv and RUN-FACTS.txt.
func TestSObjectJSON3ParentLabelNativeConformance(t *testing.T) {
	runSObjectJSON2NativeConformanceWithLanguage(t, "testdata/conformance/sobject_json3_parent_label", "ParentLabelProbe", "PARENT_LABEL|", "", "parentTechnology parentBanking parentAgriculture parentNull parentUnaliased parentMissing rootReject", "fr", "value")
}
