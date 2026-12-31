package apextest

import "testing"

// The flows before a delete, both of its triggers, the delete and the roll-ups of
// the parents make one attempt, which is made again without its refused rows.
// NATIVE delete_flow_order, delete_flow_order_more and delete_flow_order_big,
// org.tsv, istest 50.0 62.0 67.0 68.0.
//
// The rows in gaps.tsv have the right order. They differ in other things, each with
// an item of its own:
//   - FoSelfTest, Fsee: a formula that joins text and fields reaches an action empty
//     (flows7);
//   - FoSumTest.self_*, FoMoreTest.sum_self_* and sum_all_*: a flow that writes the
//     summed number of records of the same delete (KNOWN-ISSUES).
func TestDeleteOrderAnswersNativeConformance(t *testing.T) {
	for _, name := range []string{"delete_flow_order", "delete_flow_order_more", "delete_flow_order_big"} {
		t.Run(name, func(t *testing.T) { compareCapturedAnswers(t, name, "62.0") })
	}
}
