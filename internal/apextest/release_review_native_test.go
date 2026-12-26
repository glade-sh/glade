package apextest

import "testing"

// TestReleaseReviewNativeConformance has the answers that a review of a whole
// release asked for: who runs a job that a System.runAs block submits, what a job
// keeps of its submission, writes through a wider type, lists that change while
// they are compared, and a trigger method beside a local of the same name.
//
// NATIVE internal/apextest/testdata/conformance/release_review_rows/org.tsv istest 50.0, 58.0, 59.0, 62.0, 67.0, 68.0
func TestReleaseReviewNativeConformance(t *testing.T) {
	inBothTiers(t, nativeJobRows{set: "release_review_rows", versions: 6}.check)
}
