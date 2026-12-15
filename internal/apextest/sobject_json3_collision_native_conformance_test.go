package apextest

import "testing"

// Salesforce observes distinct translated labels for three cyclic collisions
// across API 50.0–68.0 on both routes. See the fixture’s org.tsv and RUN-FACTS.txt.
func TestSObjectJSON3CollisionNativeConformance(t *testing.T) {
	runSObjectJSON2NativeConformanceWithLanguage(t, "testdata/conformance/sobject_json3_collision", "SObjectJSON3CollisionProbe", "SOBJECT_COLLISION|", "", "industryA industryB industryC nullBoundary queryRejection", "fr", "value")
}
