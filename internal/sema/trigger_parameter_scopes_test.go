package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

func TestTriggerMethodParametersStayInTheirDeclaringBlock(t *testing.T) {
	// A trigger reports its first error only, so each use has its own trigger.
	for name, test := range map[string]struct {
		body string
		line int
	}{
		"parameters in their method": {"System.debug('ok');", 0},
		"another method":             {"void other() { System.debug(Contact); }", 6},
		"trigger body":               {"System.debug(Name);", 6},
		"call after a later method":  {"void helper(String localValue) { System.debug(localValue); }\n    helper(localValue);", 7},
		// NATIVE recursion, recursionLocal ../apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
		"recursion in a later method": {"void helper(String localValue) { helper(localValue); }", 0},
	} {
		result := analyzeTriggerProject(t, map[string]string{"LocalScopes.trigger": `trigger LocalScopes on Account (before insert) {
    void first(final String Contact, List<Account> Name) {
        System.debug(Contact);
        System.debug(Name);
    }
    ` + test.body + `
}`}, schema.Object{Name: "Account"})
		line := 0
		for _, d := range result.Diagnostics {
			if d.Severity != "error" {
				continue
			}
			if d.Range == nil || d.Code != "GLADESEMA013" || line != 0 {
				t.Fatalf("%s: unexpected diagnostic %+v", name, d)
			}
			line = d.Range.Start.Line
		}
		if line != test.line {
			t.Errorf("%s: error at line %d, want %d: %+v", name, line, test.line, result.Diagnostics)
		}
	}
}
