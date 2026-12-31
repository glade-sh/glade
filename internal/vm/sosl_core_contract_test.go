package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSOSLReturningWhereSignedDecimalsAndNumericOrdering(t *testing.T) {
	program, err := CompileAnonymous(`
Account low = new Account(Name = 'Numeric Low', AnnualRevenue = -1.25);
Account middle = new Account(Name = 'Numeric Middle', AnnualRevenue = 2);
Account high = new Account(Name = 'Numeric High', AnnualRevenue = 10.5);
insert new List<Account>{low, middle, high};
Test.setFixedSearchResults(new List<Id>{low.Id, middle.Id, high.Id});
List<Account> literals = (List<Account>)Search.query(
 'FIND {candidate} RETURNING Account(Id, Name WHERE (AnnualRevenue >= -1.25 AND AnnualRevenue < 0) OR AnnualRevenue >= 10.5)'
)[0];
Set<Id> literalIds = new Set<Id>();
for (Account row : literals) literalIds.add(row.Id);
System.assertEquals(new Set<Id>{low.Id, high.Id}, literalIds);

Decimal lower = -1.25;
Decimal upper = 2.5;
List<Account> bound = (List<Account>)Search.query(
 'FIND {candidate} RETURNING Account(Id, Name WHERE (AnnualRevenue >= :lower AND AnnualRevenue < :upper))'
)[0];
Set<Id> boundIds = new Set<Id>();
for (Account row : bound) boundIds.add(row.Id);
System.assertEquals(new Set<Id>{low.Id, middle.Id}, boundIds);

List<Account> numeric = (List<Account>)Search.query(
 'FIND {candidate} RETURNING Account(Id, Name WHERE AnnualRevenue < 10)'
)[0];
Set<Id> numericIds = new Set<Id>();
for (Account row : numeric) numericIds.add(row.Id);
System.assertEquals(new Set<Id>{low.Id, middle.Id}, numericIds);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestSOSLFindBooleanAndEscapedWildcardUsesOrgBackedSearch(t *testing.T) {
	program, err := CompileAnonymous(`
insert new List<Account>{
	new Account(Name = 'Red Alpha'),
	new Account(Name = 'Red Beta'),
	new Account(Name = 'Blue Alpha'),
	new Account(Name = 'Literal*Token'),
	new Account(Name = 'LiteralXToken')
};

List<Account> negative = (List<Account>)Search.query(
	'FIND {Red AND NOT Beta} RETURNING Account(Id, Name)'
)[0];
System.assertEquals(1, negative.size());
System.assertEquals('Red Alpha', negative[0].Name);

List<Account> associated = (List<Account>)Search.query(
	'FIND {Red AND NOT Blue AND Alpha} RETURNING Account(Id, Name)'
)[0];
Set<String> associatedNames = new Set<String>();
for (Account row : associated) associatedNames.add(row.Name);
// NATIVE AND NOT excludes only its own operand sosl_search_matrix/org.tsv pr_notchain anonymous 62.0 67.0
System.assertEquals(new Set<String>{'Red Alpha'}, associatedNames);

List<Account> grouped = (List<Account>)Search.query(
	'FIND {(Red OR Blue) AND Alpha} RETURNING Account(Id, Name)'
)[0];
Set<String> groupedNames = new Set<String>();
for (Account row : grouped) groupedNames.add(row.Name);
System.assertEquals(new Set<String>{'Blue Alpha', 'Red Alpha'}, groupedNames);

List<Account> literal = (List<Account>)Search.query(
	'FIND {Literal\\*Token} RETURNING Account(Id, Name)'
)[0];
System.assertEquals(1, literal.size());
System.assertEquals('Literal*Token', literal[0].Name);

List<Account> wildcard = (List<Account>)Search.query(
	'FIND {Literal*} RETURNING Account(Id, Name)'
)[0];
Set<String> wildcardNames = new Set<String>();
for (Account row : wildcard) wildcardNames.add(row.Name);
System.assertEquals(new Set<String>{'Literal*Token', 'LiteralXToken'}, wildcardNames);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestSOSLReturningWhereComparisonsAndGroupsUseFixedCandidates(t *testing.T) {
	program, err := CompileAnonymous(`
Account alpha = new Account(Name = 'Alpha');
Account beta = new Account(Name = 'Beta');
Account gamma = new Account(Name = 'Gamma');
insert new List<Account>{alpha, beta, gamma};
Test.setFixedSearchResults(new List<Id>{alpha.Id, beta.Id, gamma.Id});

List<Account> less = (List<Account>)Search.query(
	'FIND {candidate} RETURNING Account(Id, Name WHERE Name < ''Beta'' ORDER BY Name)'
)[0];
System.assertEquals(1, less.size());
System.assertEquals('Alpha', less[0].Name);

List<Account> lessEqual = (List<Account>)Search.query(
	'FIND {candidate} RETURNING Account(Id, Name WHERE Name <= ''Beta'' ORDER BY Name)'
)[0];
System.assertEquals(2, lessEqual.size());
System.assertEquals('Alpha', lessEqual[0].Name);
System.assertEquals('Beta', lessEqual[1].Name);

List<Account> greater = (List<Account>)Search.query(
	'FIND {candidate} RETURNING Account(Id, Name WHERE Name > ''Beta'' ORDER BY Name)'
)[0];
System.assertEquals(1, greater.size());
System.assertEquals('Gamma', greater[0].Name);

List<Account> greaterEqual = (List<Account>)Search.query(
	'FIND {candidate} RETURNING Account(Id, Name WHERE Name >= ''Beta'' ORDER BY Name)'
)[0];
System.assertEquals(2, greaterEqual.size());
System.assertEquals('Beta', greaterEqual[0].Name);
System.assertEquals('Gamma', greaterEqual[1].Name);

List<Account> grouped = (List<Account>)Search.query(
	'FIND {candidate} RETURNING Account(Id, Name WHERE (Name = ''Alpha'' OR Name = ''Gamma'') AND Name != ''Gamma'')'
)[0];
System.assertEquals(1, grouped.size());
System.assertEquals('Alpha', grouped[0].Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// The native dc_nested row has a Contact without an AccountId. Also exercise
// membership after a Contact acquires a lookup in the same transaction.
func TestSOSLReturningSemiJoinReadsCurrentLookup(t *testing.T) {
	program, err := CompileAnonymous(`
Account a = new Account(Name='Copper first');
Account b = new Account(Name='Copper second');
insert new List<Account>{a, b};
Contact child = new Contact(LastName='Child');
insert child;
String q = 'FIND {Copper} RETURNING Account(Id WHERE Id IN (SELECT AccountId FROM Contact))';
// NATIVE dc_nested sosl_search_matrix/org.tsv:174 anonymous 50.0
System.assertEquals(0, Search.query(q)[0].size());
child.AccountId = b.Id;
update child;
List<SObject> hits = Search.query(q)[0];
System.assertEquals(1, hits.size());
System.assertEquals(b.Id, hits[0].Id);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// Each field with the term gives one part, and no field has a text of its own.
// No row has the term in both Subject and Description.
// NATIVE internal/apextest/testdata/conformance/search_snippets/org.tsv saved 50.0, 62.0, 67.0, 68.0
func TestCaseSnippetJoinsItsFields(t *testing.T) {
	record := storage.Record{Object: "Case", Fields: map[string]storage.Value{
		"Subject":     storage.StringValue("copper qzx"),
		"Description": storage.StringValue("extra copper"),
		"Hidden__c":   storage.StringValue("copper hidden"),
		"Origin":      storage.StringValue("Phone"),
	}}
	terms := []sosl.SearchTerm{{Text: "copper"}}
	for hidden, want := range map[string]string{
		"":            "<mark>copper</mark> qzx...extra <mark>copper</mark>...<mark>copper</mark> hidden",
		"Subject":     "extra <mark>copper</mark>...<mark>copper</mark> hidden",
		"Description": "<mark>copper</mark> qzx...<mark>copper</mark> hidden",
		"Hidden__c":   "<mark>copper</mark> qzx...extra <mark>copper</mark>",
	} {
		snippet, fields := soslSnippetsForRecord(record, true, terms, func(field string) bool { return field != hidden })
		if snippet != want || len(fields.Coll.GetMap()) != 0 {
			t.Errorf("without %q: %q, by field %v", hidden, snippet, fields)
		}
	}
	record.Fields = map[string]storage.Value{"Subject": storage.StringValue("copper qzx")}
	// NATIVE snip_case sosl_search_matrix/org.tsv:258 anonymous 50.0
	if snippet, _ := soslSnippetsForRecord(record, true, terms, nil); snippet != "<mark>copper</mark> qzx" {
		t.Errorf("default snippet = %q", snippet)
	}
}
