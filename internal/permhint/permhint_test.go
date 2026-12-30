package permhint

import (
	"strings"
	"testing"
)

func TestTextBoundsTheRights(t *testing.T) {
	var rights []Refused
	for range MaxRights + 3 {
		rights = append(rights, Refused{Right: Right{Object: "A__c", Access: Read}, Profiles: []string{"a", "b", "c", "d", "e", "f"}})
	}
	text := Text(Report{Groups: []Group{{}, {Rights: rights}, {Rights: rights[:2]}}})
	if got := strings.Count(text, "\n  - "); got != MaxRights {
		t.Errorf("%d rights in\n%s", got, text)
	}
	for _, want := range []string{"user the running user (profile unknown; permission sets: none) lacks:", "profiles a, b, c, d, e and 1 more", "and 5 more"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing in\n%s", want, text)
		}
	}
	if got := Text(Report{Groups: []Group{{}}}); got != "" {
		t.Errorf("an empty report reads %q", got)
	}
}
