package apextest

import (
	"strings"
	"testing"
)

// NATIVE s_soslexp s_soslplus internal/apextest/testdata/conformance/soql_bind_operands/org.tsv saved 50.0, 62.0, 68.0
func TestSOSLBindExpressionValues(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runBindClasses(t, api, map[string]string{
				"SearchBindTest.cls": `@IsTest private class SearchBindTest {
	String nm = 'ab';
	Integer own() { return [FIND :this.nm + 'cd' IN ALL FIELDS RETURNING Contact(Id)][0].size(); }
	@IsTest static void run() {
		Contact c = new Contact(LastName = 'abcd');
		insert c;
		Test.setFixedSearchResults(new List<Id>{ c.Id });
		String s = 'cd';
		System.assertEquals(1, [FIND :('ab' + s) IN ALL FIELDS RETURNING Contact(Id)][0].size());
		System.assertEquals(1, [FIND :s + 'x' IN ALL FIELDS RETURNING Contact(Id)][0].size());
		System.assertEquals(1, [FIND :s.trim() + s RETURNING Contact(Id)][0].size());
		System.assertEquals(1, new SearchBindTest().own());
		String message = '';
		try { Search.query('FIND :s + s RETURNING Contact(Id)'); } catch (Exception e) { message = e.getMessage(); }
		System.assertNotEquals('', message);
	}
}`,
			})
		})
	}
}

// The search takes the value of the whole expression as its term.
//
// NATIVE a_soslexp a_soslplus a_soslpp a_soslq a_soslter a_soslterp a_where a_wheremul internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOSLBindExpressionTerm(t *testing.T) {
	for _, test := range []struct{ search, want string }{
		{"FIND :t + s IN ALL FIELDS RETURNING Contact(LastName)", "0"},
		{"FIND :s + 'cdef' IN ALL FIELDS RETURNING Contact(LastName)", "abcdef"},
		{"FIND :s + s IN ALL FIELDS RETURNING Contact(LastName)", "0"},
		{"FIND :s + 'cdef' + (t == '?' ? '?' : '') IN ALL FIELDS RETURNING Contact(LastName)", "abcdef"},
		{"FIND :('ab' + t) IN ALL FIELDS RETURNING Contact(LastName)", "abcdef"},
		{"FIND :(t + s) IN ALL FIELDS RETURNING Contact(LastName)", "0"},
		{"FIND :b ? s + t : 'other' IN ALL FIELDS RETURNING Contact(LastName)", "abcdef"},
		{"FIND :(b ? 'other' : s) IN ALL FIELDS RETURNING Contact(LastName)", "other"},
		{"FIND :all RETURNING Contact(LastName WHERE LastName = :s + t)", "abcdef"},
		{"FIND :all RETURNING Account(Name WHERE NumberOfEmployees = :i * 2)", "abcdef inc"},
	} {
		code := "String s = 'ab'; String t = 'cdef'; String all = 'abcdef OR other'; Boolean b = true; Integer i = 3;\n" +
			"insert new List<SObject>{ new Contact(LastName = 'abcdef'), new Contact(LastName = 'other'), new Account(Name = 'abcdef inc', NumberOfEmployees = 6), new Account(Name = 'other inc', NumberOfEmployees = 3) };\n" +
			"List<SObject> rows = [" + test.search + "][0];\n" +
			"String out = String.valueOf(rows.size());\n" +
			"for (SObject row : rows) { out = String.valueOf(row.get(row instanceof Account ? 'Name' : 'LastName')); }\n" +
			"System.assert(false, 'OUT:' + rows.size() + ':' + out);"
		index := loadTestIndex(t, emptyProjectAtAPI(t, "68.0"))
		want := "OUT:1:" + test.want
		if test.want == "0" {
			want = "OUT:0:0"
		}
		if got := bindAnonymousOutcome(t, index, code, "68.0"); !strings.Contains(got, want) {
			t.Errorf("%s: %s, want %s", test.search, got, want)
		}
	}
}
