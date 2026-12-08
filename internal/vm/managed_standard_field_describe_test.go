package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestManagedCallerStandardFieldMapKeepsSubscriberFieldDistinct(t *testing.T) {
	testManagedCallerStandardFieldMap(t, storage.FieldString, nil, "")
}

func TestManagedCallerStandardFieldMapTwinLookupRelationship(t *testing.T) {
	testManagedCallerStandardFieldMap(t, storage.FieldReference, []string{"Contact"}, `
System.assertEquals('Collide__r', local.getRelationshipName());
System.assertEquals('pkg__Collide__r', packaged.getRelationshipName());
Account holder = new Account();
holder.putSObject(fields.get('pkg__Collide__c'), new Contact(LastName = 'Packaged'));
holder.putSObject(fields.get('Collide__c'), new Contact(LastName = 'Subscriber'));
System.assertEquals('Packaged', ((Contact) holder.getSObject(fields.get('pkg__Collide__c'))).LastName);
System.assertEquals('Subscriber', ((Contact) holder.getSObject(fields.get('Collide__c'))).LastName);`)
}

func testManagedCallerStandardFieldMap(t *testing.T, fieldType storage.FieldType, targets []string, extraAssertions string) {
	t.Helper()
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			account := storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{
				"Collide__c":      {APIName: "Collide__c", Label: "Subscriber", Type: fieldType, ReferenceTo: targets},
				"pkg__Collide__c": {APIName: "pkg__Collide__c", Label: "Packaged", Type: fieldType, ReferenceTo: targets},
				"LocalOnly__c":    {APIName: "LocalOnly__c", Type: storage.FieldString},
			}}
			org.Objects["Account"] = storage.ObjectState{Definition: account}
			machine := New(nil)
			machine.SetOrg(&org)
			body, err := CompileAnonymousWithOptions(`
Map<String, Schema.SObjectField> fields = Account.SObjectType.getDescribe().fields.getMap();
Schema.DescribeFieldResult local = fields.get('Collide__c').getDescribe();
Schema.DescribeFieldResult packaged = fields.get('pkg__Collide__c').getDescribe();
System.assertEquals('Collide__c', local.getName());
System.assertEquals('Subscriber', local.getLabel());
System.assertEquals('pkg__Collide__c', packaged.getName());
System.assertEquals('Packaged', packaged.getLabel());
System.assertEquals('pkg__Collide__c', Account.Collide__c.getDescribe().getName());
System.assertEquals(null, fields.get('Account.Collide__c'));
System.assertEquals(null, fields.get('Account.pkg__Collide__c'));
System.assert(fields.keySet().contains('collide__c'));
System.assert(fields.keySet().contains('pkg__collide__c'));
System.assertEquals('LocalOnly__c', fields.get('LocalOnly__c').getDescribe().getName());
System.assertEquals(null, fields.get('pkg__LocalOnly__c'));
System.assertEquals(false, fields.containsKey('pkg__LocalOnly__c'));
`+extraAssertions, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			caller := Class{Name: "DescribeOwner", Namespace: "pkg", Access: "global", Methods: map[string]Method{
				"observe": {Name: "DescribeOwner.observe", ClassName: "DescribeOwner", Namespace: "pkg", SourceContextBound: true, Access: "global", APIVersion: api, IsStatic: true, Program: body},
			}}
			if err := machine.RegisterClass(caller); err != nil {
				t.Fatal(err)
			}
			entry, err := CompileAnonymousWithOptions(`pkg.DescribeOwner.observe();`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(entry); err != nil {
				t.Fatal(err)
			}
		})
	}
}
