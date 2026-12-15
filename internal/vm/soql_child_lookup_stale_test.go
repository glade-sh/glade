package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const childLookupProbeSeed = `
Account parent = new Account(Name='Parent');
Account destination = new Account(Name='Destination');
insert new List<Account>{parent, destination};
Contact contact = new Contact(LastName='Child', LeadSource='Web', AccountId=parent.Id);
insert contact;
Opportunity deal = new Opportunity(Name='Deal', StageName='Prospecting', CloseDate=Date.today(), AccountId=parent.Id);
insert deal;
Id parentId = parent.Id;
`

func runChildLookupProbe(t *testing.T, api, route, body string) error {
	t.Helper()
	org := storage.NewOrgState()
	org.APIVersion = api
	for _, name := range []string{"Account", "Contact", "Opportunity"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(childLookupProbeSeed+body, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if route == "istest" {
		machine.EnableTestContext()
		method := Method{Name: "ChildLookupProbe.observe", ClassName: "ChildLookupProbe", APIVersion: api, SourceContextBound: true, IsStatic: true, Modifiers: []string{"IsTest"}, Program: program}
		if err := machine.RegisterClass(Class{Name: "ChildLookupProbe", APIVersion: api, IsTest: true, Methods: map[string]Method{"observe": method}}); err != nil {
			t.Fatal(err)
		}
		_, err := machine.callMethod(method, nil, &Result{})
		return err
	}
	_, err = machine.Execute(program)
	return err
}

func TestRound5ChildLookupStaleUpdate(t *testing.T) {
	// R5G3-29. Updating the snapshots restores the original parent,
	// and an explicit null on either snapshot clears the stored lookup.
	for _, major := range []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 68} {
		api := fmt.Sprintf("%d.0", major)
		t.Run("istest/"+api, func(t *testing.T) {
			err := runChildLookupProbe(t, api, "istest", `
Account p = [SELECT Name, (SELECT LastName FROM Contacts), (SELECT Name FROM Opportunities)
             FROM Account WHERE Id=:parentId WITH USER_MODE];
Contact c = p.Contacts[0];
Opportunity o = p.Opportunities[0];
update new Contact(Id=c.Id, AccountId=destination.Id);
update new Opportunity(Id=o.Id, AccountId=destination.Id);
c.LastName = 'Changed';
o.Name = 'Changed';
System.assert(Database.update(c, false).isSuccess());
System.assert(Database.update(o, false).isSuccess());
System.assertEquals(parentId, [SELECT AccountId FROM Contact WHERE Id=:c.Id].AccountId);
System.assertEquals(parentId, [SELECT AccountId FROM Opportunity WHERE Id=:o.Id].AccountId);
c.AccountId = null;
o.AccountId = null;
System.assert(Database.update(c, false).isSuccess());
System.assert(Database.update(o, false).isSuccess());
System.assertEquals(null, [SELECT AccountId FROM Contact WHERE Id=:c.Id].AccountId);
System.assertEquals(null, [SELECT AccountId FROM Opportunity WHERE Id=:o.Id].AccountId);
`)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, route := range []string{"istest", "anonymous"} {
		t.Run(route+"/61.0/dynamic", func(t *testing.T) {
			err := runChildLookupProbe(t, "61.0", route, `
List<Account> rows = Database.query('SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
Opportunity child = rows[0].Opportunities[0];
update new Opportunity(Id=child.Id, AccountId=destination.Id);
child.Description = 'Changed';
update child;
System.assertEquals(parentId, [SELECT AccountId FROM Opportunity WHERE Id=:child.Id].AccountId);
child.AccountId = null;
System.assert(Database.update(child, false).isSuccess());
System.assertEquals(null, [SELECT AccountId FROM Opportunity WHERE Id=:child.Id].AccountId);
`)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSavedOpportunityLookupQueryScope(t *testing.T) {
	const query = "SELECT Id, (SELECT Id FROM Opportunities) FROM Account USING SCOPE Everything WHERE Id = :parentId"
	for _, api := range []string{"67.0", "68.0"} {
		for _, tc := range []struct{ route, expression, want string }{
			{"inline", "[" + query + "]", "invalid use of query scope/Destination"},
			{"dynamic", "Database.query('" + query + "')", "1/Parent"},
		} {
			t.Run(api+"/"+tc.route, func(t *testing.T) {
				err := runChildLookupProbe(t, api, "istest", fmt.Sprintf(`
List<Account> rows;
String outcome;
try { rows = %s; outcome = String.valueOf(rows.size()); }
catch (QueryException e) { outcome = e.getMessage(); }
update new Opportunity(Id=deal.Id, AccountId=destination.Id);
System.assertEquals(destination.Id, [SELECT AccountId FROM Opportunity WHERE Id=:deal.Id].AccountId);
if (rows != null && !rows.isEmpty()) {
    Opportunity child = rows[0].Opportunities[0];
    child.Name = 'Saved';
    update child;
}
System.assertEquals('%s', outcome + '/' + [SELECT Account.Name FROM Opportunity WHERE Id=:deal.Id].Account.Name);
`, tc.expression, tc.want))
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
