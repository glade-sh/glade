package apextest

import "testing"

// TestSObjectJSON3MultiHopNativeConformance replays the native multi-hop projections and predicates
// captured twice at API 50.0–68.0. See the fixture’s org.tsv and RUN-FACTS.txt.
func TestSObjectJSON3MultiHopNativeConformance(t *testing.T) {
	runSObjectJSON2NativeConformanceWithLanguage(t, "testdata/conformance/sobject_json3_multihop", "MultiHopProbe", "MULTIHOP_LABEL|", "", "directTechnology directBanking qualified missing locator child", "fr", "value")
}
