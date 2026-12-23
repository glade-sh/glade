package sema

import (
	"slices"
	"testing"
)

// NATIVE a_thisids a_thisfldc a_thisself a_thisnm a_thisbody s_thisstat s_thisstatc internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindThisCall(t *testing.T) {
	static := []string{"This cannot be referenced in a static context"}
	for _, bind := range []string{":this.ids()", ":this.mp.keySet()", ":this.me().nm", ":this.nm.trim()"} {
		query := "[SELECT Id FROM Contact WHERE Name = " + bind + "]"
		for _, test := range []struct {
			name, file, source string
			want               []string
		}{
			{"method", "Probe.cls", "public class Probe { void m() { List<Contact> q = " + query + "; } }", nil},
			{"block", "Probe.cls", "public class Probe { static Integer n; @AuraEnabled public void m() { if (true) { for (Contact c : " + query + ") { } } } }", nil},
			{"constructor", "Probe.cls", "public class Probe { public Probe() { List<Contact> q = " + query + "; } }", nil},
			{"inner", "Probe.cls", "public class Probe { static void s() { } class Inner { void m() { List<Contact> q = " + query + "; } } }", nil},
			{"getter", "Probe.cls", "public class Probe { List<Contact> p { get { return " + query + "; } } }", nil},
			{"initializer", "Probe.cls", "public class Probe { List<Contact> q; { q = " + query + "; } }", nil},
			{"anonymous class", "", "class C { void m() { List<Contact> q = " + query + "; } }\nnew C().m();", nil},
			{"static method", "Probe.cls", "public class Probe { static void m() { List<Contact> q = " + query + "; } }", static},
			{"static getter", "Probe.cls", "public class Probe { static List<Contact> p { get { return " + query + "; } } }", static},
			{"static initializer", "Probe.cls", "public class Probe { static List<Contact> q; static { q = " + query + "; } }", static},
			{"static field", "Probe.cls", "public class Probe { static List<Contact> q = " + query + "; }", static},
			{"test method", "Probe.cls", "@IsTest private class Probe { @IsTest static void m() { List<Contact> q = " + query + "; } }", static},
			{"trigger", "Probe.trigger", "trigger Probe on Account (before insert) { List<Contact> q = " + query + "; }", static},
			{"anonymous", "", "List<Contact> q = " + query + ";", static},
		} {
			if got := queryBindMessages(test.file, test.source); !slices.Equal(got, test.want) {
				t.Errorf("%s %s: %q, want %q", bind, test.name, got, test.want)
			}
		}
	}
}
