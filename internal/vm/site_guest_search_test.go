package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSiteGuestSearchOrder(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyOrgShape(&org, []string{"Sites"})
	storage.SeedInitialProjectVisualforceSite(&org, "Shop", "Shop", "shop", true)
	for _, user := range org.Objects["User"].Records {
		user.Fields["LastName"] = storage.StringValue("Harbor")
	}
	program, err := CompileAnonymous(`
Id actor = UserInfo.getUserId();
User other = [SELECT Id FROM User WHERE Id != :actor LIMIT 1];
User automated = [SELECT Id FROM User WHERE UserType = 'AutomatedProcess' LIMIT 1];
System.assertEquals(automated.Id, other.Id);
User firstById = [SELECT Id, UserType FROM User WHERE Id != :actor ORDER BY Id LIMIT 1];
System.assertEquals('Guest', firstById.UserType);
List<SObject> hits = Search.query('FIND {Harbor} RETURNING User(Id, UserType)')[0];
System.assertEquals(4, hits.size());
System.assertEquals(actor, hits[0].Id);
System.assertEquals(other.Id, hits[1].Id);
System.assertEquals('Guest', ((User)hits[2]).UserType);
System.assertEquals('Guest', ((User)hits[3]).UserType);
String filter = 'FIND {Harbor} RETURNING User(Id WHERE Id != \'' + actor + '\'';
System.assertEquals(other.Id, Search.query(filter + ' LIMIT 1)')[0][0].Id);
System.assertEquals(firstById.Id, Search.query(filter + ' ORDER BY Id LIMIT 1)')[0][0].Id);
`)
	if err != nil {
		t.Fatal(err)
	}
	fixed, err := CompileAnonymous(`
User firstById = [SELECT Id FROM User WHERE UserType = 'Guest' LIMIT 1];
User other = [SELECT Id FROM User WHERE UserType = 'AutomatedProcess' LIMIT 1];
Test.setFixedSearchResults(new List<Id>{firstById.Id, other.Id});
System.assertEquals(firstById.Id, Search.query('FIND {Harbor} RETURNING User(Id LIMIT 1)')[0][0].Id);
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer SetBoundTier(tier == "bound")()
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			machine.EnableTestContext()
			if _, err := machine.Execute(fixed); err != nil {
				t.Fatal(err)
			}
		})
	}
}
