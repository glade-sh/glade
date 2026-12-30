package storage

import "testing"

// NATIVE flow_decisions/org.tsv logic_*, 62.0: every combination of three conditions.
func TestFlowLogicHolds(t *testing.T) {
	for logic, want := range map[string]func(a, b, c bool) bool{
		"":                 func(a, b, c bool) bool { return a && b && c },
		"and":              func(a, b, c bool) bool { return a && b && c },
		"or":               func(a, b, c bool) bool { return a || b || c },
		"1 AND (2 OR 3)":   func(a, b, c bool) bool { return a && (b || c) },
		"(1 AND 2) OR 3":   func(a, b, c bool) bool { return a && b || c },
		"1 AND NOT(2)":     func(a, b, c bool) bool { return a && !b },
		"NOT (1 AND 2)":    func(a, b, c bool) bool { return !(a && b) },
		"3 or (not(1))":    func(a, b, c bool) bool { return c || !a },
		"((1)AND(2))OR(3)": func(a, b, c bool) bool { return a && b || c },
	} {
		if !FlowLogicValid(logic, 3) {
			t.Errorf("%q is not valid", logic)
		}
		for n := range 8 {
			value := []bool{n&4 != 0, n&2 != 0, n&1 != 0}
			got, ok := FlowLogicHolds(logic, 3, func(i int) (bool, bool) { return value[i], true })
			if !ok || got != want(value[0], value[1], value[2]) {
				t.Errorf("%q of %v: %v %v", logic, value, got, ok)
			}
		}
	}
	for _, logic := range []string{"1 XOR 2", "4", "0", "1 AND", "(1", "1)", "1 2", "-1", "1 ANDY 2", "NOT"} {
		if FlowLogicValid(logic, 3) {
			t.Errorf("%q is valid", logic)
		}
	}
	// A condition that cannot be evaluated counts only where it can change the result.
	unread := func(i int) (bool, bool) { return i == 0, i != 1 }
	if got, ok := FlowLogicHolds("1 OR 2", 3, unread); !got || !ok {
		t.Errorf("1 OR 2: %v %v", got, ok)
	}
	if _, ok := FlowLogicHolds("1 AND 2", 3, unread); ok {
		t.Error("1 AND 2 is evaluated")
	}
}
