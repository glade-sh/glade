package apextest

import "testing"

// The parts of a statement run in the order that Salesforce recorded, with
// bound bodies and in the interpreter alone.
func TestOrderOfEvaluationRows(t *testing.T) {
	for _, set := range []string{"receiver_then_argument", "null_on_the_way", "getter_before_a_changed_field", "increment_of_a_list_element", "getter_in_a_query"} {
		t.Run(set, func(t *testing.T) { compareTurnAnswersBothWays(t, set) })
	}
}

func TestReceiverAndArgumentOrder(t *testing.T) {
	compareTurnAnswersBothWays(t, "receiver_and_argument_order", "one", "two")
}
