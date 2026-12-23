package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSOQLSubqueryParentBaseDifferential(t *testing.T) {
	for _, api := range []string{"50.0", "61.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			source := `
Account parent = new Account(Name='Parent');
insert parent;
insert new Contact(LastName='Child', LeadSource='Web', AccountId=parent.Id);
Contact root = [SELECT Id, LastName, toLabel(LeadSource) PickLabel
                FROM Contact WHERE AccountId = :parent.Id WITH USER_MODE];
System.assertEquals('Web', root.get('PickLabel'));
System.assertEquals(false, root.getPopulatedFieldsAsMap().containsKey('AccountId'));
Account explicitLookup = [SELECT Id,(SELECT Id, AccountId FROM Contacts)
                          FROM Account WHERE Id = :parent.Id];
System.assertEquals(parent.Id, explicitLookup.Contacts[0].AccountId);
Account defaultLookup = [SELECT Id,(SELECT Id FROM Contacts) FROM Account WHERE Id = :parent.Id];
System.assertEquals(true, defaultLookup.Contacts[0].getPopulatedFieldsAsMap().containsKey('AccountId'));
Account systemLookup = [SELECT Id,(SELECT Id FROM Contacts) FROM Account WHERE Id = :parent.Id WITH SYSTEM_MODE];
System.assertEquals(true, systemLookup.Contacts[0].getPopulatedFieldsAsMap().containsKey('AccountId'));
Account childWindow = [SELECT Id,(SELECT Id FROM Contacts LIMIT 1)
                       FROM Account WHERE Id = :parent.Id WITH USER_MODE];
System.assertEquals(true, childWindow.Contacts[0].getPopulatedFieldsAsMap().containsKey('AccountId'));
`
			switch api {
			case "61.0":
				source += `
insert new Opportunity(Name='Child', AccountId=parent.Id, StageName='Prospecting', CloseDate=Date.today());
Id parentId = parent.Id;
Account mixed = Database.query('SELECT Id,(SELECT Id, toLabel(StageName) aCcOuNtId FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
Opportunity child = mixed.Opportunities[0];
System.assertEquals(new List<Object>{parentId, child.Id, 'Prospecting'}, child.getPopulatedFieldsAsMap().values());
`
			case "68.0":
				source += `
Account implicitLookup = [SELECT Id,(SELECT Id, LastName FROM Contacts)
                          FROM Account WHERE Id = :parent.Id WITH USER_MODE];
System.assertEquals(parent.Id, implicitLookup.Contacts[0].getPopulatedFieldsAsMap().get('AccountId'));
`
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "Contact")
			if api == "61.0" {
				storage.EnsureStandardObject(&org, "Opportunity")
			}
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSOQLSubqueryParentMixedAliasTextOrder(t *testing.T) {
	const api = "61.0"
	program, err := CompileAnonymousWithOptions(`
Account parent = new Account(Name='Parent');
insert parent;
insert new Opportunity(Name='Child', AccountId=parent.Id, StageName='Prospecting', CloseDate=Date.today());
Id parentId = parent.Id;
Account found = Database.query('SELECT Id,(SELECT toLabel(StageName) aCcOuNtId, Id FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
Opportunity child = found.Opportunities[0];
System.assertEquals('Opportunity:{AccountId=' + parentId + ', Id=' + child.Id + ', aCcOuNtId=Prospecting}', String.valueOf(child));
`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = api
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Opportunity")
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestSOQLSubqueryExactAliasPreservesIDValidation(t *testing.T) {
	for _, tc := range []struct {
		name, api, query, child string
	}{
		{
			name: "inline Contact", api: "68.0", child: "Contact",
			query: "List<Account> rows = [SELECT Id, (SELECT Id, toLabel(LeadSource) AccountId FROM Contacts) FROM Account WHERE Id = 'bad' WITH USER_MODE];",
		},
		{
			name: "dynamic Opportunity", api: "61.0", child: "Opportunity",
			query: "List<Account> rows = Database.query('SELECT Id, (SELECT Id, toLabel(StageName) AccountId FROM Opportunities) FROM Account WHERE Id = \\'bad\\' WITH USER_MODE');",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "try {" + tc.query + `
	System.assert(false, 'Expected a QueryException');
} catch (QueryException e) {
	System.assertEquals('invalid ID field: bad', e.getMessage());
}
`
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = tc.api
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, tc.child)
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSOQLSubqueryParentUserModeUpdate(t *testing.T) {
	const api = "61.0"
	program, err := CompileAnonymousWithOptions(
		`
Account parent = new Account(Name='Parent');
insert parent;
Opportunity original = new Opportunity(Name='Original', AccountId=parent.Id, StageName='Prospecting', CloseDate=Date.today());
insert original;
Id parentId = parent.Id;
Account selected = Database.query('SELECT Id,(SELECT Id FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
Opportunity child = selected.Opportunities[0];
System.assertEquals(parentId, child.getPopulatedFieldsAsMap().get('AccountId'));
child.Name = 'Updated';
try {
    update as user child;
    System.assert(false, 'Expected the queried lookup to require edit access');
} catch (DmlException e) {
    System.assert(e.getMessage().contains('fields being inaccessible on Sobject Opportunity'), e.getMessage());
}
update child;
System.assertEquals('Updated', [SELECT Name FROM Opportunity WHERE Id = :original.Id].Name);
child.put('accountid', parentId);
try {
    update as user child;
    System.assert(false, 'Expected the lookup assignment to require edit access');
} catch (SecurityException e) {
    System.assertEquals('Access to field \'Opportunity.AccountId\' denied', e.getMessage());
}
`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = api
	for _, object := range []string{"Account", "Opportunity", "ObjectPermissions", "FieldPermissions"} {
		storage.EnsureStandardObject(&org, object)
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
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
