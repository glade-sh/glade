//go:build cgo

package apexast

import "testing"

// FuzzNormalizeInlineSOQL exercises the inline SOQL source normalizers
// (formula predicates and compact DateTime offsets) on arbitrary Apex
// source. They rewrite source text before parsing, so malformed or
// adversarial queries must never panic them.
func FuzzNormalizeInlineSOQL(f *testing.F) {
	seeds := []string{
		"public class C { void m() { List<Account> a = [SELECT Id FROM Account WHERE Name = 'Acme']; } }",
		"public class C { void m() { List<Account> a = [SELECT Id FROM Account WHERE IsActive__c = TRUE AND Amount__c > 100]; } }",
		"public class C { void m() { List<Opportunity> o = [SELECT Id, Amount FROM Opportunity WHERE CloseDate >= 2026-01-01 AND CreatedDate < 2026-12-17T10:00:00+0000]; } }",
		"public class C { void m() { List<Account> a = [SELECT Id FROM Account WHERE CreatedDate >= 2026-01-01T00:00:00-0530 AND LastModifiedDate <= 2026-12-31T23:59:59Z]; } }",
		"public class C { void m() { List<Account> a = [SELECT Id FROM Account WHERE CreatedDate >= 2026-01-01T00:00:00+05:30]; } }",
		"public class C { void m() { List<List<SObject>> r = [FIND {Acme} IN ALL FIELDS RETURNING Account(Id, Name)]; } }",
		"// [SELECT Id FROM Account WHERE CreatedDate = 2026-01-01T00:00:00+0000]\npublic class C {}",
		"/* [SELECT Id FROM Account] */ public class C { String s = '[SELECT Id FROM Account]'; }",
		"public class C { void m() { List<Account> a = [SELECT FROM WHERE ((( ]; } }",
		"public class C { void m() { List<Account> a = [SELECT Id FROM Account WHERE CreatedDate = 2026-13-45T99:99:99+9999]; } }",
		"public class C { void m() { List<Account> a = [SELECT Id FROM Account WHERE Name = 'unterminated]; } }",
		"public class C { void m() { List<Account> a = [SELECT Id FROM Account WHERE Formula__c = ]; } }",
		"[[[[SELECT",
		"",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 64<<10 {
			t.Skip()
		}
		_ = normalizeInlineSOQLFormula(source)
		_ = normalizeInlineQueryOffsets(source)
		_ = normalizeInlineQueryOffsets(normalizeInlineSOQLFormula(source))
		_ = normalizeInlineSOQLFormula(normalizeInlineQueryOffsets(source))
	})
}
