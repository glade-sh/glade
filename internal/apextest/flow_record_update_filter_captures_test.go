package apextest

import "testing"

// NATIVE flow_record_update_filter/org.tsv istest 62.0. The filter of an update of
// $Record sees the new value, or the one that an Assignment gave it. Where it does not
// hold, a flow before a save still stores the assigned value, one after a save nothing.
func TestFlowRecordUpdateFilterAnswersNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_record_update_filter", "62.0")
}
