package apextest

import "testing"

// A merge runs the flows before the delete of the records it takes away, and any
// refusal fails it whole.
// NATIVE merge_delete_flows/org.tsv and merge_delete_flows_more/org.tsv istest 50.0
// 62.0 67.0 68.0, merge_delete_flows_text/org.tsv istest 62.0.
//
// Accepted difference: when the before trigger refuses both losers, Salesforce names
// one of the two, and which one changes from run to run in the same org. Glade
// always names the first. merge_delete_flows_text leaves those rows out, as no fixed
// answer can match them; TestMergeReportsTheRefusedLoser has Glade's choice.
func TestMergeDeleteFlowsAnswerNativeConformance(t *testing.T) {
	for _, name := range []string{"merge_delete_flows", "merge_delete_flows_more", "merge_delete_flows_text"} {
		t.Run(name, func(t *testing.T) { compareCapturedAnswers(t, name, "62.0") })
	}
}
