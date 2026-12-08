package vm

import (
	"github.com/glade-sh/glade/internal/storage"
	"testing"
)

func TestSOSLTemporalRelativeLiteralRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, query := range []string{
			"[FIND 'Temporal' IN ALL FIELDS RETURNING Contact(Id WHERE CreatedDate = LAST_N_DAYS:1)]",
			`Search.query('FIND \'Temporal\' IN ALL FIELDS RETURNING Contact(Id WHERE CreatedDate = LAST_N_DAYS:1)')`,
		} {
			t.Run(api+"/"+query, func(t *testing.T) {
				source := "Contact row=new Contact(LastName='Temporal probe'); insert row; Test.setFixedSearchResults(new List<Id>{row.Id}); List<List<SObject>> matches=" + query + "; System.assertEquals(1,matches[0].size());"
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := testDataOrg()
				org.APIVersion = api
				storage.EnsureStandardObject(&org, "Contact")
				machine := New(nil)
				machine.SetOrg(&org)
				machine.EnableTestContext()
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestSOSLReturningRelationshipWithDateLiteral(t *testing.T) {
	const source = `
Account parent = new Account(Name='Temporal parent');
insert parent;
Contact row = new Contact(LastName='Temporal', AccountId=parent.Id, Birthdate=Date.newInstance(2000,1,1));
insert row;
Test.setFixedSearchResults(new List<Id>{row.Id});
List<List<SObject>> dynamicRows = Search.query('FIND \'Temporal\' IN ALL FIELDS RETURNING Contact(Id, Account.Name WHERE Birthdate = 2000-01-01)');
List<List<SObject>> inlineRows = [FIND 'Temporal' IN ALL FIELDS RETURNING Contact(Id, Account.Name WHERE Birthdate = 2000-01-01)];
System.assertEquals(1,dynamicRows[0].size());
System.assertEquals(1,inlineRows[0].size());
System.assertEquals(row.Id,inlineRows[0][0].Id);
System.assertEquals('Temporal parent',((Contact)inlineRows[0][0]).Account.Name);
`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	org := testDataOrg()
	org.APIVersion = "67.0"
	storage.EnsureStandardObject(&org, "Contact")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
