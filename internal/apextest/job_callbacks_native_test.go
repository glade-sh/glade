package apextest

import "testing"

// NATIVE job_callbacks/org.tsv isTest and anonymous 50.0, 62.0, 67.0, 68.0
func TestJobCallbacksNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "job_callbacks")
}

// NATIVE iterable_batch_scope/org.tsv:2 istest 50.0
func TestIterableBatchScopeNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "iterable_batch_scope")
}
