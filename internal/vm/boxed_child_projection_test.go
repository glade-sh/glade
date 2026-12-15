package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestBoxedChildProjectionRetainsListType(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	for i, name := range []string{"Parent__c", "Child__c"} {
		fields := map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}
		var relations []storage.Relationship
		if name == "Child__c" {
			relations = []storage.Relationship{{Field: "Parent__c", ParentObjects: []string{"Parent__c"}, ParentRelationship: "Parent__r", ChildRelationship: "Children__r"}}
			fields["Parent__c"] = storage.Field{APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Parent__c"}, RelationshipName: "Parent__r", ChildRelationshipName: "Children__r"}
		}
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name, KeyPrefix: fmt.Sprintf("a0%d", i), SharingModel: "Private", Fields: fields, Relations: relations}, Records: map[storage.ID]storage.Record{}}
	}
	// At API 62 the user-mode subquery requires read access to the lookup
	// before its child projection can reach the cast assertions.
	storage.EnsureStandardObject(&org, "FieldPermissions")
	const grantID = "0FP000000000001"
	org.Objects["FieldPermissions"].Records[grantID] = storage.Record{
		ID: grantID, Object: "FieldPermissions", Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(storage.DefaultProfileID), "SObjectType": storage.StringValue("Child__c"),
			"Field": storage.StringValue("Child__c.Parent__c"), "PermissionsRead": storage.BooleanValue(true),
		},
	}
	for _, fields := range []string{"Id,Name", "Name,Id"} {
		t.Run(fields, func(t *testing.T) {
			machine := New(nil)
			fixture := org.Clone()
			machine.SetOrg(&fixture)
			// The captured C11 Q3 administrator has read access to the child lookup.
			permissionIdentityPut(machine, "FieldPermissions", "0FP000000000998", map[string]storage.Value{
				"ParentId":        storage.IDValue(storage.ID(machine.profileOwnedPermissionSetID(storage.DefaultProfileID))),
				"SObjectType":     storage.StringValue("Child__c"),
				"Field":           storage.StringValue("Child__c.Parent__c"),
				"PermissionsRead": storage.BooleanValue(true),
			})
			machine.EnableTestContext()
			machine.testContext.CurrentUser = vmValueFromRecord(fixture.Objects["User"].Records[storage.DefaultUserID])
			program, err := CompileAnonymousWithOptions(`
Parent__c p=new Parent__c(Name='parent'); insert p;
insert new Child__c(Name='child', Parent__c=p.Id);
User actor = new User(Id=UserInfo.getUserId());
System.runAs(actor) {
    System.assertEquals(true, Child__c.Parent__c.getDescribe().isAccessible());
    List<SObject> rows = Database.query('SELECT Id,(SELECT `+fields+` FROM Children__r) FROM Parent__c WITH USER_MODE');
    Object boxed = rows[0].getPopulatedFieldsAsMap().get('Children__r');
    System.assertEquals(1, ((List<SObject>)boxed).size());
    try { SObject record=(SObject)boxed; System.assert(false,'boxed list cast succeeded'); }
    catch (TypeException e) { System.assertEquals('Invalid conversion from runtime type List<Child__c> to SObject',e.getMessage()); }
}`, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterClass(Class{Name: "ProjectionTest", IsTest: true, APIVersion: "62.0", Methods: map[string]Method{"run": {IsStatic: true, APIVersion: "62.0", ReturnType: "void", Program: program}}}); err != nil {
				t.Fatal(err)
			}
			entry, err := CompileAnonymousWithOptions("run();", CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteTestInClass(entry, "ProjectionTest"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
