package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A child linked through a DML result's getId() must keep its parent's delete
// rules: a restricted lookup blocks the delete and a cascading one removes the
// child, exactly as when the child is linked through the parent's Id field.
func TestDatabaseSaveResultIDKeepsDeleteRelationships(t *testing.T) {
	for _, api := range []string{"55.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			machine := New(nil)
			org := testDataOrg()
			org.Objects["Contact"] = storage.ObjectState{
				Definition: storage.ObjectDefinition{
					APIName:   "Contact",
					KeyPrefix: "003",
					Fields: map[string]storage.Field{
						"LastName":  {APIName: "LastName", Type: storage.FieldString},
						"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
					},
					Relations: []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, RestrictedDelete: true}},
				},
				Records: make(map[storage.ID]storage.Record),
			}
			org.Objects["Line__c"] = storage.ObjectState{
				Definition: storage.ObjectDefinition{
					APIName:   "Line__c",
					KeyPrefix: "a01",
					Fields: map[string]storage.Field{
						"Name":      {APIName: "Name", Type: storage.FieldString},
						"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
					},
					Relations: []storage.Relationship{{Field: "Parent__c", ParentObjects: []string{"Account"}, CascadeDelete: true}},
				},
				Records: make(map[storage.ID]storage.Record),
			}
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`
Account restricted = new Account(Name='Restricted parent');
Database.SaveResult restrictedSaved = Database.insert(restricted, false);
insert new Contact(LastName='Blocker', AccountId=restrictedSaved.getId());
Boolean failed = false;
try {
	delete restricted;
} catch (DmlException e) {
	failed = e.getDmlType(0) == StatusCode.DELETE_FAILED;
}
System.assert(failed, 'restricted delete must fail');
System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Id = :restricted.Id]);

Account cascading = new Account(Name='Cascading parent');
Database.SaveResult cascadingSaved = Database.insert(cascading, false);
insert new Line__c(Name='Owned', Parent__c=cascadingSaved.getId());
delete cascading;
System.assertEquals(0, [SELECT COUNT() FROM Line__c]);
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
