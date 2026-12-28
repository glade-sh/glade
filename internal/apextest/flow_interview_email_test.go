package apextest

import "testing"

// NATIVE flow_interview_email/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
// A refusal or throw rolls back the email and follows the send's fault path.
func TestFlowInterviewEmailTriggerNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_interview_email", "62.0") })
}
