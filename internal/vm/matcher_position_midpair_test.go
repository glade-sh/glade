package vm

import "testing"

func TestMatcherMidPairGateShapes(t *testing.T) {
	// ^|. is the captured native row; the other shapes are uncaptured and
	// listed so a change to the gate is deliberate.
	cases := map[string]bool{
		"":       true,
		"x*":     true,
		"^|.":    true,
		"$|.":    true,
		"(?:)|.": true,
		"a?|.":   false,
		"x+":     false,
		"^":      false,
		"(^|.)":  false,
		"^|.*":   false,
	}
	for src, want := range cases {
		plan, err := compileRegexp2PlanForInput("Matcher.replaceAll", src, "x")
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		s := &matcherMidPairSubject{}
		got, err := s.allows(plan)
		if err != nil || got != want {
			t.Errorf("%q: allows=%v err=%v, want %v", src, got, err, want)
		}
	}
}
