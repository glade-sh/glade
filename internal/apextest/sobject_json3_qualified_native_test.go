package apextest

import "testing"

// TestSObjectJSON3QualifiedNativeConformance replays the native qualified projections and predicates
// captured twice at API 50.0–68.0. See the fixture’s org.tsv and RUN-FACTS.txt.
func TestSObjectJSON3QualifiedNativeConformance(t *testing.T) {
	runSObjectJSON2NativeConformanceWithLanguage(t, "testdata/conformance/sobject_json3_qualified", "QualifiedLabelProbe", "QUALIFIED_LABEL|", "", "qualifiedAccount qualifiedOpportunity qualifiedTask statusTask statusOrder statusContract parentOpportunity semiIndustry semiStage semiMissing", "fr", "value")
}
