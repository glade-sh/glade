package sema

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// queryBindMessages gives the bind errors of a source file.
func queryBindMessages(file, source string) []string {
	var out []string
	for _, d := range newQuerySemanticsChecker(typesys.Index{}).checkFile(file, source) {
		if d.Code == "GLADESEMA_QUERY_BIND" {
			out = append(out, d.Message)
		}
	}
	return out
}

// NATIVE a_when a_whenfor a_whenout s_when s_whenout internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindSwitchBranchVariableScope(t *testing.T) {
	const query = "List<Contact> q = [SELECT Id FROM Contact WHERE AccountId = :acc.Id];"
	wrappers := map[string]string{
		"anonymous":            "SObject o; BODY",
		"class":                "public class Probe { void m(SObject o) { BODY } }",
		"static":               "public class Probe { static void m(SObject o) { BODY } }",
		"inner":                "public class Probe { class Inner { void m(SObject o) { BODY } } }",
		"static initializer":   "public class Probe { static SObject o; static { BODY } }",
		"instance initializer": "public class Probe { SObject o; { BODY } }",
		"getter":               "public class Probe { SObject o; Integer n { get { BODY return 1; } } }",
		"setter":               "public class Probe { SObject o; Integer n { get; set { BODY } } }",
		"trigger":              "trigger Probe on Account (before insert) { for (SObject o : Trigger.new) { BODY } }",
		"test":                 "@IsTest private class Probe { @IsTest static void m() { SObject o; System.runAs(u) { BODY } } }",
	}
	for _, test := range []struct {
		body    string
		unknown bool
	}{
		{"switch on o { when Account acc { " + query + " } }", false},
		{"switch on o { WHEN\n Schema.Account\n acc\n{ " + query + " } when else { } }", false},
		{"switch on o { when Account acc { if (true) { for (Contact c : [SELECT Id FROM Contact WHERE AccountId = :acc.Id]) { } } } }", false},
		{"switch on o { when Contact con { } when Account acc { " + query + " } }", false},
		{"switch on o { when Account acc { } } " + query, true},
		{query + " switch on o { when Account acc { } }", true},
		{"switch on o { when Account acc { } when Contact con { " + query + " } }", true},
		{"switch on o { when Account acc { } when else { " + query + " } }", true},
		{"String s = 'when Account acc {'; /* when Account acc { */ " + query, true},
	} {
		for name, wrapper := range wrappers {
			file := "Probe.cls"
			if name == "trigger" {
				file = "Probe.trigger"
			}
			var want []string
			if test.unknown {
				want = []string{"Variable does not exist: acc"}
			}
			if got := queryBindMessages(file, strings.Replace(wrapper, "BODY", test.body, 1)); !slices.Equal(got, want) {
				t.Errorf("%s: %s: %q, want %q", name, test.body, got, want)
			}
		}
	}
}
