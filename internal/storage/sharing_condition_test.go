package storage

import "testing"

// Only an operator with a form of value that a row shows may give access.
func TestCriteriaSharingConditionCaptured(t *testing.T) {
	for _, tc := range []struct {
		operation string
		captured  []string
		not       []string
	}{
		{"equals", []string{"closed", "Is closed", "open,closed", ""}, []string{"open, closed", "open,,closed", `"open,closed"`, " closed", "closed,"}},
		{"notEqual", []string{"closed", "open,closed", ""}, []string{"open, closed", "open,,closed", `"closed"`}},
		{"contains", []string{"lose", "pen,lose"}, []string{"", "pen,,lose"}},
		{"notContain", []string{"lose"}, []string{"", "pen,lose"}},
		{"startsWith", []string{"clo"}, []string{"", "ope,clo"}},
		{"includes", nil, []string{"closed", ""}},
		{"greaterThan", nil, []string{"a"}},
		{"", nil, []string{"closed", ""}},
	} {
		for _, value := range tc.captured {
			if !(CriteriaSharingCondition{Operation: tc.operation, Value: value}).Captured() {
				t.Errorf("%s %q is left out, but has a row", tc.operation, value)
			}
		}
		for _, value := range tc.not {
			if (CriteriaSharingCondition{Operation: tc.operation, Value: value}).Captured() {
				t.Errorf("%s %q gives access without a row", tc.operation, value)
			}
		}
	}
}
