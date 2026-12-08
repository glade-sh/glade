package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

func TestTriggerMethodParametersStayInTheirDeclaringBlock(t *testing.T) {
	result := analyzeTriggerProject(t, map[string]string{"LocalScopes.trigger": `trigger LocalScopes on Account (before insert) {
    void first(final String Contact, List<Account> Name) {
        System.debug(Contact);
        System.debug(Name);
    }
    void other() {
        System.debug(Contact);
    }
    System.debug(Name);
    void helper(String localValue) { helper(localValue); }
    helper(localValue);
}`}, schema.Object{Name: "Account"})
	var actual []int
	for _, d := range result.Diagnostics {
		if d.Severity == "error" {
			if d.Range == nil || d.Code != "GLADESEMA013" {
				t.Fatalf("unexpected diagnostic %+v", d)
			}
			actual = append(actual, d.Range.Start.Line)
		}
	}
	if len(actual) != 4 || actual[0] != 7 || actual[1] != 9 || actual[2] != 10 || actual[3] != 11 {
		t.Fatalf("unexpected diagnostics %+v", result.Diagnostics)
	}
}
