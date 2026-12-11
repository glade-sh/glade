package apextest

import "testing"

// TestSObjectJSON3MorePredicatesNativeConformance replays the native stages and predicates
// captured twice at API 50.0–68.0. See the fixture’s org.tsv and RUN-FACTS.txt.
func TestSObjectJSON3MorePredicatesNativeConformance(t *testing.T) {
	runSObjectJSON2NativeConformanceWithLanguage(t, "testdata/conformance/sobject_json3_more_predicates", "MorePredicateProbe", "MORE_PREDICATE|", "", "stageProspecting stageQualification stageNeeds stageMaster stageMissing childProspecting childQualification parentPredicate", "fr", "value")
}
