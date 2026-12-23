package soql

import (
	"slices"
	"testing"
)

// NATIVE a_mul a_muld a_mulr a_div a_muland a_mullim s_bindshift s_bindand s_bindcmp internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLOperatorBinds(t *testing.T) {
	const from = "SELECT Id FROM Account "
	for _, test := range []struct {
		clauses, lowered string
		binds            []string
	}{
		{"WHERE N__c > :i * 2", "WHERE N__c > :((i * 2))", []string{"i * 2"}},
		{"WHERE N__c > :i*2", "WHERE N__c > :((i*2))", []string{"i*2"}},
		{"WHERE N__c > :2 * i", "WHERE N__c > :((2 * i))", []string{"2 * i"}},
		{"WHERE N__c > : i / 2 AND Name = 'x'", "WHERE N__c > : ((i / 2)) AND Name = 'x'", []string{"i / 2"}},
		{"WHERE N__c > :i + 2 * a.b", "WHERE N__c > :((i + 2 * a.b))", []string{"i + 2 * a.b"}},
		{"WHERE N__c > :xs.size() * xs[0]", "WHERE N__c > :((xs.size() * xs[0]))", []string{"xs.size() * xs[0]"}},
		{"WHERE (N__c > :i * 2) OR N__c = 1", "WHERE (N__c > :((i * 2))) OR N__c = 1", []string{"i * 2"}},
		{"WHERE N__c IN (:i * 2, :i, :3 * i)", "WHERE N__c IN (:((i * 2)), :i, :((3 * i)))", []string{"i * 2", "i", "3 * i"}},
		{"ORDER BY Id LIMIT :i * 2 OFFSET :i / 2", "ORDER BY Id LIMIT :((i * 2)) OFFSET :((i / 2))", []string{"i * 2", "i / 2"}},
		{"WHERE Name = '* :i * 2' AND N__c > :i * 2", "WHERE Name = '* :i * 2' AND N__c > :((i * 2))", []string{"i * 2"}},
		{"WHERE N__c = :n << 1 LIMIT 1", "WHERE N__c = :((n << 1)) LIMIT 1", []string{"n << 1"}},
		{"WHERE N__c = :n >>> 1 | 2 ^ i & 1", "WHERE N__c = :((n >>> 1 | 2 ^ i & 1))", []string{"n >>> 1 | 2 ^ i & 1"}},
		{"WHERE B__c = :b && b OR Id = null", "WHERE B__c = :((b && b)) OR Id = null", []string{"b && b"}},
		{"WHERE B__c = :b||!c ORDER BY Id", "WHERE B__c = :((b||!c)) ORDER BY Id", []string{"b||!c"}},
		{"WHERE B__c = :!b && c", "WHERE B__c = :((!b && c))", []string{"!b && c"}},
		{"WHERE B__c = :n >= 1 AND B__c = :n != 2", "WHERE B__c = :((n >= 1)) AND B__c = :((n != 2))", []string{"n >= 1", "n != 2"}},
		{"WHERE B__c = :(n > 1) AND N__c = 1", "WHERE B__c = :(((n > 1))) AND N__c = 1", []string{"(n > 1)"}},
		{"WHERE N__c = :(i + 1) * 2 AND N__c = 1", "WHERE N__c = :(((i + 1) * 2)) AND N__c = 1", []string{"(i + 1) * 2"}},
		{"WHERE N__c = :i * (i + -1)", "WHERE N__c = :((i * (i + -1)))", []string{"i * (i + -1)"}},
		{"WHERE Name = :s ?? 'x' LIMIT 1", "WHERE Name = :((s ?? 'x')) LIMIT 1", []string{"s ?? 'x'"}},
		{"WHERE Name = :n > 1 ? 'a' : 'b' LIMIT 1", "WHERE Name = :((n > 1 ? 'a' : 'b')) LIMIT 1", []string{"n > 1 ? 'a' : 'b'"}},
		{"WHERE Id IN :new Set<Id>{ a, b }", "WHERE Id IN :new Set<Id>{ a, b }", []string{"new Set<Id>{ a, b }"}},
		{"WHERE B__c = :a instanceof Account ORDER BY Id", "WHERE B__c = :((a instanceof Account)) ORDER BY Id", []string{"a instanceof Account"}},
		{"WHERE B__c = :i > = 1 LIMIT 1", "WHERE B__c = :((i  >= 1)) LIMIT 1", []string{"i > = 1"}},
		{"WHERE N__c > :i /* x */ * 2/* y */ LIMIT 1", "WHERE N__c > :((i         * 2))        LIMIT 1", []string{"i /* x */ * 2"}},
		{"WHERE N__c > :i > > 1 AND N__c > :i > > > 1", "WHERE N__c > :((i  >> 1)) AND N__c > :((i   >>> 1))", []string{"i > > 1", "i > > > 1"}},
		{"WHERE CreatedDate > 2020-01-01T00:00:00.000+01:00 AND N__c > :i * 2", "WHERE CreatedDate > 2020-01-01T00:00:00.000+01:00 AND N__c > :((i * 2))", []string{"i * 2"}},
		{"WHERE N__c > :i++ * 2 AND N__c = :5 + i", "WHERE N__c > :((i++ * 2)) AND N__c = :((5 + i))", []string{"i++ * 2", "5 + i"}},
		{"WHERE N__c > :i * AND N__c = 1", "WHERE N__c > :((i *)) AND N__c = 1", []string{"i *"}},
		{"WHERE N__c > :i + 2", "WHERE N__c > :i + 2", []string{"i + 2"}},
		{"WHERE N__c > :f(i * 2)", "WHERE N__c > :f(i * 2)", []string{"f(i * 2)"}},
		{"WHERE N__c > :i /* two */ LIMIT 1", "WHERE N__c > :i           LIMIT 1", []string{"i"}},
		{"WHERE N__c > :i // two\n LIMIT 1", "WHERE N__c > :i       \n LIMIT 1", []string{"i"}},
		{"WHERE CreatedDate = LAST_N_DAYS:2 AND N__c > :i * 2", "WHERE CreatedDate = LAST_N_DAYS:2 AND N__c > :((i * 2))", []string{"i * 2"}},
	} {
		if _, err := ParseInline(from + test.clauses); err != nil {
			t.Errorf("%s: %v", test.clauses, err)
		}
		lowered := LowerInlineBinds(from + test.clauses)
		if lowered != from+test.lowered {
			t.Errorf("%s: lowered to %s", test.clauses, lowered)
		}
		if _, err := Parse(lowered); err != nil {
			t.Errorf("%s: %v", lowered, err)
		}
		found, err := InlineBindExpressions(from + test.clauses)
		if err != nil {
			t.Fatal(err)
		}
		var texts []string
		for _, bind := range found {
			texts = append(texts, bind.Text)
		}
		if !slices.Equal(texts, test.binds) {
			t.Errorf("%s: binds %q, want %q", test.clauses, texts, test.binds)
		}
	}
	for _, clauses := range []string{
		"WHERE N__c > :i % 2", "WHERE N__c > 2 * 3", "WHERE N__c * 2 > :i",
		"WHERE CreatedDate = LAST_N_DAYS:2 * i", "WHERE CreatedDate = LAST_N_DAYS : 2 * i", "LIMIT 2 * 3",
	} {
		if _, err := ParseInline(from + clauses); err == nil {
			t.Errorf("%s: parsed", clauses)
		}
	}
}
