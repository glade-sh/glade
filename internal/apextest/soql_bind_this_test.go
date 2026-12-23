package apextest

import (
	"cmp"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE a_thisids a_thisfldc a_thisself a_thisnm s_thisids internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindOfThisCallValues(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runBindClasses(t, api, map[string]string{
				"ThisBindTest.cls": `@IsTest private class ThisBindTest {
	virtual class Base { protected Map<Id, String> mp = new Map<Id, String>(); Set<Id> ids() { return mp.keySet(); } }
	class Nested {
		String nm;
		Set<Id> kept = new Set<Id>();
		Nested(Account a) { nm = ' ' + a.Name + ' '; kept.add(a.Id); this.found = [SELECT COUNT() FROM Account WHERE Id IN :this.ids()]; }
		Integer found;
		Integer two { get { return [SELECT COUNT() FROM Account WHERE Id IN :this.ids()] * 2; } }
		Set<Id> ids() { return kept; }
		Nested me() { return this; }
		String trimmed() { return nm.trim(); }
		Integer byName() { return [SELECT COUNT() FROM Account WHERE Name = :this.nm.trim()]; }
		Integer bySelf() { return [SELECT COUNT() FROM Account WHERE Name = :this.me().trimmed()]; }
		Integer rows() { Integer n = 0; for (Account a : [SELECT Id FROM Account WHERE Id IN :this.ids() LIMIT :this.ids().size()]) { n++; } return n; }
	}
	@IsTest static void run() {
		insert new Account(Name = 'other');
		Account a = new Account(Name = 'one');
		insert a;
		Nested i = new Nested(a);
		System.assertEquals(1, i.found);
		System.assertEquals(2, i.two);
		System.assertEquals(1, i.byName());
		System.assertEquals(1, i.bySelf());
		System.assertEquals(1, i.rows());
	}
}`,
			})
		})
	}
}

// A first member that the class and its parents do not have is refused once, and
// so is this in static code.
//
// NATIVE s_thisids s_thisnope s_thisnofld s_thisnofldc s_thisstat s_thisstatc internal/apextest/testdata/conformance/soql_bind_operands/org.tsv saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindOfThisMembers(t *testing.T) {
	const missing = "Method does not exist or incorrect signature: void "
	for _, test := range []struct{ member, bind, want string }{
		{"void m()", "IN :this.ids()", ""},
		{"void m()", "IN :this.parentIds()", ""},
		{"void m()", "IN :this.names", ""},
		{"void m()", "= :this.names.get(0)", ""},
		{"void m()", "= :this.toString()", ""},
		{"void m()", "= :this.nope()", missing + "nope() from the type Probe"},
		{"void m()", "IN :this.ids(1)", missing + "ids(Integer) from the type Probe"},
		{"void m()", "= :this.nope().trim()", missing + "nope() from the type Probe"},
		{"void m()", "= :this.zz", "Variable does not exist: zz"},
		{"void m()", "= :this.zz.trim()", "Variable does not exist: zz"},
		{"static void m()", "IN :this.ids()", "This cannot be referenced in a static context"},
		{"static void m()", "IN :this.names", "This cannot be referenced in a static context"},
	} {
		root := emptyProjectAtAPI(t, "68.0")
		classes := filepath.Join(root, "force-app/main/default/classes")
		writeFile(t, filepath.Join(classes, "Base.cls"), "public virtual class Base { protected List<String> names; protected Set<String> parentIds() { return null; } }")
		writeFile(t, filepath.Join(classes, "Probe.cls"), "public class Probe extends Base { Set<String> ids() { return null; } "+test.member+" { List<Contact> q = [SELECT Id FROM Contact WHERE LastName "+test.bind+"]; } }")
		var got, want []string
		for _, item := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
			if item.Severity == diagnostic.Error {
				got = append(got, cmp.Or(item.NativeMessage, item.Message))
			}
		}
		if test.want != "" {
			want = []string{test.want}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s %s: %q, want %q", test.member, test.bind, got, want)
		}
	}
}
