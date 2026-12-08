package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecPartialQueriedChildInsertIndexesSuccessfulSibling(t *testing.T) {
	const source = `
Account parent = new Account(Name='Parent');
insert as system parent;
insert as system new Contact(LastName='Child', AccountId=parent.Id);
Account loaded = [SELECT Id, Name, (SELECT Id FROM Contacts) FROM Account WHERE Id=:parent.Id];
Account rejected = loaded.clone(false, true, false, false);
Account sibling = new Account(Name='Sibling');
List<Database.SaveResult> results = Database.insert(new List<Account>{rejected, sibling}, false, AccessLevel.USER_MODE);
System.assertEquals(2, results.size());
System.assert(results[1].isSuccess());
System.assertNotEquals(null, sibling.Id);
System.assertEquals(sibling.Id, results[1].getId());
System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Id=:sibling.Id], 'ID lookup');
List<Account> byName = [SELECT Id FROM Account WHERE Name='Sibling'];
System.assertEquals(1, byName.size(), 'Name index lookup');
System.assertEquals(sibling.Id, byName[0].Id);
System.assertEquals(false, results[0].isSuccess());
System.assertEquals(StatusCode.INVALID_FIELD_FOR_INSERT_UPDATE, results[0].getErrors()[0].getStatusCode());
System.assertEquals(null, rejected.Id);
`
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "Contact")
			account := org.Objects["Account"]
			account.Definition.Indexes = []storage.IndexDefinition{
				{Name: "Account.Name", Object: "Account", Fields: []string{"Name"}},
			}
			org.Objects["Account"] = account
			storage.RebuildObjectIndexes(&org, "Account")

			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
