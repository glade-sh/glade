package vm

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// record.Contacts is a new list for each read, so a call on it, or a written
// element, changes that list alone, wherever the record is and whatever made it.
//
// NATIVE internal/apextest/testdata/conformance/platform_collection_getters/org.tsv PlfChildRowsT.run istest 50.0, 62.0, 67.0, 68.0
func TestAChangeOfChildRowsLeavesTheRecord(t *testing.T) {
	const query = "[SELECT Id, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account LIMIT 1]"
	const look = " System.debug('rows ' + a.Contacts.size() + ' ' + a.Contacts[0].LastName);"
	for _, tc := range []struct{ name, source, want string }{
		{"clear", "Account a = " + query + "; a.Contacts.clear();" + look, "rows 2 d"},
		{"add", "Account a = " + query + "; a.Contacts.add(new Contact(LastName = 'x'));" + look, "rows 2 d"},
		{"addAll", "Account a = " + query + "; a.Contacts.addAll(new List<Contact>{ new Contact(LastName = 'x') });" + look, "rows 2 d"},
		{"remove", "Account a = " + query + "; System.assertEquals('d', a.Contacts.remove(0).LastName);" + look, "rows 2 d"},
		{"in another case", "Account a = " + query + "; A.CONTACTS.clear();" + look, "rows 2 d"},
		{"a row itself", "Account a = " + query + "; a.Contacts.get(0).LastName = 'n';" + look, "rows 2 n"},
		{"a list that keeps them", "Account a = " + query + "; List<Contact> c = a.Contacts; c.clear(); System.assertEquals(0, c.size());" + look, "rows 2 d"},
		{"set", "Account a = " + query + "; a.Contacts.set(0, new Contact(LastName = 'x'));" + look, "rows 2 d"},
		{"add at 0", "Account a = " + query + "; a.Contacts.add(0, new Contact(LastName = 'x'));" + look, "rows 2 d"},
		{"sort", "Account a = " + query + "; a.Contacts.sort();" + look, "rows 2 d"},
		{"an element", "Account a = " + query + "; a.Contacts[0] = new Contact(LastName = 'x');" + look, "rows 2 d"},
		{"an element that keeps its row", "Account a = " + query + "; a.Contacts[0].LastName = 'n';" + look, "rows 2 n"},
		{"two lists", "Account a = " + query + "; List<Contact> c = a.Contacts; List<Contact> e = a.Contacts; c.clear(); System.assertEquals(2, e.size()); System.assert(a.Contacts !== a.Contacts); System.assert(a.Contacts[0] === a.Contacts[0]);" + look, "rows 2 d"},
		{"through getSObjects", "Account a = " + query + "; a.getSObjects('Contacts').clear(); List<SObject> held = a.getSObjects('Contacts'); held.remove(0); System.assertEquals(2, a.getSObjects('Contacts').size());" + look, "rows 2 d"},
		{"in a list", "List<Account> l = new List<Account>{ " + query + " }; l[0].Contacts.clear(); l[0].Contacts[0] = null; Account a = l[0];" + look, "rows 2 d"},
		{"in a map", "Map<String, Account> m = new Map<String, Account>{ 'k' => " + query + " }; m.get('k').Contacts.remove(0); Account a = m.get('k');" + look, "rows 2 d"},
		{"a clone", "Account a = ((Account) " + query + ").clone(true, true); a.Contacts.clear();" + look, "rows 2 d"},
		{"from JSON", "Account a = (Account) JSON.deserialize('{\"attributes\":{\"type\":\"Account\"},\"Contacts\":{\"totalSize\":2,\"done\":true,\"records\":[{\"attributes\":{\"type\":\"Contact\"},\"LastName\":\"d\"},{\"attributes\":{\"type\":\"Contact\"},\"LastName\":\"c\"}]}}', Account.class); a.Contacts.clear(); a.Contacts.add(new Contact(LastName = 'x')); a.Contacts[0] = new Contact(LastName = 'x');" + look, "rows 2 d"},
		// The marks of addToRelationship and markForDelete stay on the record, as
		// they did: no row asks for them.
		{"marks", "Account a = " + query + "; a.Contacts.addToRelationship(new Contact(LastName = 'x')); System.debug('rows ' + a.Contacts.size() + ' added ' + a.Contacts.getAddedToRelationship().size());", "rows 2 added 1"},
		{"marks of a record from JSON", "Account a = (Account) JSON.deserialize('{\"attributes\":{\"type\":\"Account\"},\"Contacts\":{\"totalSize\":2,\"done\":true,\"records\":[{\"attributes\":{\"type\":\"Contact\"},\"LastName\":\"d\"},{\"attributes\":{\"type\":\"Contact\"},\"LastName\":\"c\"}]}}', Account.class); a.Contacts.addToRelationship(new Contact(LastName = 'x')); System.debug('rows ' + a.Contacts.size() + ' added ' + a.Contacts.getAddedToRelationship().size());", "rows 2 added 1"},
		{"rows that the query did not ask for", "Account a = [SELECT Id FROM Account LIMIT 1]; List<Contact> c = a.Contacts; System.assertEquals(0, c.size()); System.debug('rows ' + a.Contacts.size());", "rows 0"},
		{"a record made with an Id", "Account a = new Account(Id = [SELECT Id FROM Account LIMIT 1].Id); List<Contact> c = a.Contacts; System.assertEquals(0, c.size()); System.debug('rows ' + a.Contacts.size());", "rows 0"},
		{"a record without rows", "Account a = new Account(Name = 'n'); a.Contacts.add(new Contact(LastName = 'x')); System.debug('rows ' + a.Contacts.size());", "rows 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymous("Account made = new Account(Name = 'p'); insert made; insert new List<Contact>{ new Contact(LastName = 'c', AccountId = made.Id), new Contact(LastName = 'd', AccountId = made.Id) };\n" + tc.source)
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			var contact storage.ObjectState
			contact.Definition = storage.ObjectDefinition{
				APIName: "Contact", KeyPrefix: "003",
				Fields: map[string]storage.Field{
					"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
					"LastName":  {APIName: "LastName", Type: storage.FieldString},
				},
				Relations: []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, ParentRelationship: "Account", ChildRelationship: "Contacts"}},
			}
			contact.SetRecords(make(map[storage.ID]storage.Record))
			org.Objects["Contact"] = contact
			machine := New(nil)
			machine.SetOrg(&org)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(result.Debug, tc.want) {
				t.Fatalf("got %q, want %q", result.Debug, tc.want)
			}
		})
	}
}
