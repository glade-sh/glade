package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native JSON R239/R240 establish QueryResult deserialization and raw-array
// rejection. TestValueEdgesNativeConformance covers the captured child envelopes.
func TestExecJSONDeserializeSObjectChildRelationship(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{name: "queryResultEnvelopeAccepted", source: `
Account source = (Account)JSON.deserialize('{"Name":"Parent","Contacts":{"totalSize":1,"done":true,"records":[{"attributes":{"type":"Contact"},"LastName":"Child"}]}}', Account.class);
System.assertEquals(1, source.Contacts.size());
System.assertEquals('Child', source.Contacts[0].LastName);
`},
		{name: "rawChildArrayRejected", source: `
Boolean rejected = false;
try {
    Account source = (Account)JSON.deserialize('{"Contacts":[{"LastName":"Child"}]}', Account.class);
} catch (JSONException error) {
    rejected = true;
    System.assertEquals('QueryResult must start with \'{\'', error.getMessage());
}
System.assertEquals(true, rejected);
`},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			program, err := CompileAnonymous(test.source)
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := testDataOrg()
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "Contact")
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestQueriedChildRelationshipJSONRoundTrip(t *testing.T) {
	for _, tc := range []struct{ child, relationship, queryName, field, constructor string }{
		{"Contact", "Contacts", "Contacts__r", "LastName", "new Contact(LastName='Child', AccountId=a.Id)"},
		{"Contact", "Contacts", "Contacts__R", "LastName", "new Contact(LastName='Child', AccountId=a.Id)"},
		{"Note", "Notes", "Notes__r", "Title", "new Note(Title='Child', Body='Text', ParentId=a.Id)"},
	} {
		t.Run(tc.queryName, func(t *testing.T) {
			org := testDataOrg()
			org.APIVersion = "62.0"
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, tc.child)
			program, err := CompileAnonymousWithOptions(fmt.Sprintf(`Account a = new Account(Name='Parent');
insert a;
%[1]s child = %[4]s;
insert child;
Account row = [SELECT Id, (SELECT Id, %[3]s FROM %[5]s) FROM Account WHERE Id = :a.Id];
String payload = JSON.serialize(row);
Account decoded = (Account)JSON.deserialize(payload, Account.class);
System.assertEquals(1, decoded.%[2]s.size());
System.assertEquals(child.Id, decoded.%[2]s[0].Id);
System.assertEquals('Child', decoded.%[2]s[0].%[3]s);
Map<String,Object> fields = (Map<String,Object>)JSON.deserializeUntyped(payload);
System.assert(fields.containsKey('%[2]s'));
System.assertEquals(false, fields.containsKey('%[5]s'));`, tc.child, tc.relationship, tc.field, tc.constructor, tc.queryName), CompileOptions{APIVersion: org.APIVersion})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := candidatePlanMachine(&org).Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
