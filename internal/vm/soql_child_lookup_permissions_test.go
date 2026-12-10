package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRound5ChildLookupReadOnlyUserUpdate(t *testing.T) {
	// The API 61 user-mode update control on the comparison revision
	// allows an untouched lookup but checks edit access for an assignment.
	const api = "61.0"
	org := storage.NewOrgState()
	org.APIVersion = api
	for _, name := range []string{"Account", "Contact", "Opportunity", "ObjectPermissions", "FieldPermissions"} {
		storage.EnsureStandardObject(&org, name)
	}
	const profile = "00e000000000099"
	put := func(object string, id storage.ID, fields map[string]storage.Value) {
		org.Objects[object].Records[id] = storage.Record{ID: id, Object: object, Fields: fields}
	}
	put("ObjectPermissions", "110000000000098", map[string]storage.Value{
		"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue("Account"),
		"PermissionsRead": storage.BooleanValue(true),
	})
	put("ObjectPermissions", "110000000000099", map[string]storage.Value{
		"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue("Opportunity"),
		"PermissionsRead": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(true),
	})
	put("FieldPermissions", "0FP000000000098", map[string]storage.Value{
		"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue("Opportunity"),
		"Field":           storage.StringValue("Opportunity.AccountId"),
		"PermissionsRead": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(false),
	})
	put("FieldPermissions", "0FP000000000099", map[string]storage.Value{
		"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue("Opportunity"),
		"Field":           storage.StringValue("Opportunity.Name"),
		"PermissionsRead": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(true),
	})
	machine := New(nil)
	machine.SetOrg(&org)
	machine.executionUser = Object("User")
	machine.executionUser.Fields["Id"] = String("005000000000099")
	machine.executionUser.Fields["ProfileId"] = String(profile)
	program, err := CompileAnonymousWithOptions(childLookupProbeSeed+`
Account selected = Database.query('SELECT Id,(SELECT Id FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
Opportunity child = selected.Opportunities[0];
System.assertEquals(parentId, child.getPopulatedFieldsAsMap().get('AccountId'));
update new Opportunity(Id=child.Id, AccountId=destination.Id);
child.Name = 'Updated';
update as user child;
System.assertEquals('Updated', [SELECT Name FROM Opportunity WHERE Id=:child.Id].Name);
System.assertEquals(destination.Id, [SELECT AccountId FROM Opportunity WHERE Id=:child.Id].AccountId);
child.Name = 'Upserted';
upsert as user child;
System.assertEquals('Upserted', [SELECT Name FROM Opportunity WHERE Id=:child.Id].Name);
System.assertEquals(destination.Id, [SELECT AccountId FROM Opportunity WHERE Id=:child.Id].AccountId);
child.put('accountid', parentId);
try {
	update as user child;
	System.assert(false, 'Expected the lookup assignment to require edit access');
} catch (SecurityException e) {
	System.assert(e.getMessage().contains('Opportunity.AccountId'));
}
`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	// The saved USER_MODE query must omit an unreadable lookup and keep a
	// readable, unassigned lookup out of user-mode DML.
	storage.EnsureStandardObject(&org, "User")
	put("User", "005000000000099", map[string]storage.Value{"ProfileId": storage.IDValue(profile), "IsActive": storage.BooleanValue(true)})
	for _, query := range []struct {
		name, setup, where, fields, updatedName string
	}{
		{name: "saved", where: "Id=:parentId", fields: "Name, AccountId", updatedName: "Updated"},
		{name: "saved-in", setup: "Set<Id> ids = new Set<Id>{parentId};", where: "Id IN :ids", fields: "AccountId, Name", updatedName: "Saved"},
	} {
		for _, readable := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/readable=%t", query.name, readable), func(t *testing.T) {
				state := org.Clone()
				state.Objects["FieldPermissions"].Records["0FP000000000098"].Fields["PermissionsRead"] = storage.BooleanValue(readable)
				saved := New(nil)
				saved.SetOrg(&state)
				saved.executionUser = machine.executionUser
				saved.EnableTestContext()
				body, err := CompileAnonymousWithOptions(childLookupProbeSeed+fmt.Sprintf(`
%s
Account row = Database.query('SELECT Id,(SELECT Id FROM Opportunities) FROM Account WHERE %s WITH USER_MODE');
Opportunity child = row.Opportunities[0];
System.assertEquals(%t, child.getPopulatedFieldsAsMap().containsKey('AccountId'));
update new Opportunity(Id=child.Id, AccountId=destination.Id);
child.Name = '%s';
update as user child;
Opportunity stored = [SELECT %s FROM Opportunity WHERE Id=:child.Id];
System.assertEquals('%s', stored.Name);
System.assertEquals(destination.Id, stored.AccountId);
`, query.setup, query.where, readable, query.updatedName, query.fields, query.updatedName), CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				method := Method{Name: "LookupTest.observe", ClassName: "LookupTest", APIVersion: api, SourceContextBound: true, IsStatic: true, Modifiers: []string{"IsTest"}, Program: body}
				if err := saved.RegisterClass(Class{Name: "LookupTest", APIVersion: api, IsTest: true, Methods: map[string]Method{"observe": method}}); err != nil {
					t.Fatal(err)
				}
				if _, err := saved.callMethod(method, nil, &Result{}); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
