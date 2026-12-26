package vm

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Children that no query asked for are never loaded: record.Contacts is an
// empty list, whatever made the record and whoever inserted children meanwhile.
// getSObjects gives null for a record made in Apex and throws for one that a
// query gave without them.
func TestChildrenThatNoQueryAskedForAreNotLoaded(t *testing.T) {
	const (
		see = ` Integer n = 0; for (Contact c : a.Contacts) { n++; } List<Contact> held = a.Contacts;
String said = a.Contacts.size() + ' ' + n + ' ' + held.size() + ' ' + new List<Contact>(a.Contacts).size() + ' ';
try { List<SObject> c = a.getSObjects('Contacts'); said += c == null ? 'null' : '' + c.size(); } catch (Exception e) { said += e.getTypeName() + ' ' + e.getMessage(); }
System.debug(said);`
		none   = "0 0 0 0 null"
		throws = "0 0 0 0 System.SObjectException SObject row was retrieved via SOQL without querying the requested field: Account.Contacts"
	)
	for _, tc := range []struct{ name, source, want string }{
		{"queried with the rows", "Account a = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Name = 'p'];", "2 2 2 2 2"},
		{"queried without the rows", "Account a = [SELECT Id FROM Account WHERE Name = 'p'];", throws},
		{"a clone of a queried record", "Account q = [SELECT Id, Name FROM Account WHERE Name = 'p']; Account a = q.clone(true);", throws},
		{"not saved", "Account a = new Account(Name = 'n');", none},
		{"made with the Id", "Account a = new Account(Id = p.Id);", none},
		{"newSObject with the Id", "Account a = (Account) Account.SObjectType.newSObject(p.Id);", none},
		{"inserted, the children after it", "Account a = p;", none},
		{"a child between two reads", "Account a = p; System.assertEquals(0, a.Contacts.size()); insert new Contact(LastName = 'z', AccountId = p.Id);", none},
		{"updated", "Account a = p; update a;", none},
		{"upserted", "Account a = p; upsert a;", none},
		{"a clone of a made record", "Account a = p.clone(true);", none},
		{"a deep clone of a made record", "Account a = p.clone(true, true);", none},
		{"from JSON", "Account a = (Account) JSON.deserialize(JSON.serialize(p), Account.class);", none},
	} {
		for _, api := range []string{"50.0", "62.0", "67.0"} {
			program, err := CompileAnonymousWithOptions("Account p = new Account(Name = 'p'); insert p; insert new List<Contact>{ new Contact(LastName = 'c', AccountId = p.Id), new Contact(LastName = 'd', AccountId = p.Id) };\n"+tc.source+see, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			org := testDataOrg()
			org.Objects["Contact"] = storage.ObjectState{
				Definition: storage.ObjectDefinition{
					APIName: "Contact", KeyPrefix: "003",
					Fields: map[string]storage.Field{
						"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
						"LastName":  {APIName: "LastName", Type: storage.FieldString},
					},
					Relations: []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, ParentRelationship: "Account", ChildRelationship: "Contacts"}},
				},
				Records: map[storage.ID]storage.Record{},
			}
			machine := New(nil)
			machine.SetOrg(&org)
			result, err := machine.Execute(program)
			if err != nil {
				t.Errorf("%s, API %s: %v", tc.name, api, err)
			} else if !slices.Contains(result.Debug, tc.want) {
				t.Errorf("%s, API %s: got %q, want %q", tc.name, api, result.Debug, tc.want)
			}
		}
	}
}
