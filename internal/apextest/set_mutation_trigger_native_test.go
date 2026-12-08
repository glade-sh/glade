package apextest

import "testing"

func TestSetMutationTriggerNativeConformance(t *testing.T) {
	runReviewTriggerNative(t, "testdata/conformance/set-mutation-iteration", "trigger-mutation", "mutation")
}
