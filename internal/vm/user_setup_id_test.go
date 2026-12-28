package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Imported setup records can be ahead of the local allocation counter.
func occupyUserSetupIDs(t *testing.T, org *storage.OrgState, object string) {
	t.Helper()
	storage.EnsureStandardObject(org, object)
	storage.EnsureMutableObjectRecords(org, object)
	state := org.Objects[object]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	generator := storage.NewRuntimeIDGeneratorForOrg(org)
	generator.Sequences[object] = org.IDSequences[object]
	for _, long := range []bool{false, true} {
		id, err := generator.NextUnoccupied(object, state.Records)
		if err != nil {
			t.Fatal(err)
		}
		if long {
			id = storage.ID(storage.ID18(string(id)))
		}
		fields := map[string]storage.Value{"Name": storage.StringValue("Imported")}
		if object == "Group" {
			fields["Type"] = storage.StringValue("Regular")
		}
		state.PutRecord(id, storage.Record{Object: object, ID: id, Fields: fields})
		t.Cleanup(func() {
			rows := org.Objects[object].Records
			if rows[id].Fields["Name"].String != "Imported" {
				t.Errorf("replaced imported %s (ID length %d)", object, len(id))
			}
			if long {
				if _, duplicate := rows[id[:15]]; duplicate {
					t.Errorf("reused long %s ID in short form", object)
				}
			}
		})
	}
	org.Objects[object] = state
}

func executeUserSetup(t *testing.T, body string, objects ...string) {
	t.Helper()
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer SetBoundTier(tier == "bound")()
			org := testDataOrg()
			storage.EnsureDeterministicPlatformData(&org)
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			for _, object := range objects {
				occupyUserSetupIDs(t, &org, object)
			}
			program, err := CompileAnonymous(body)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

const insertPlusUser = `
Account a = new Account(Name='Home');
insert a;
Contact c = new Contact(AccountId=a.Id, LastName='Member');
insert c;
Profile p = [SELECT Id FROM Profile WHERE UserType='PowerCustomerSuccess' LIMIT 1];
String address = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
User member = new User(ProfileId=p.Id, ContactId=c.Id, LastName='Member', Alias='member',
    Username=address, Email=address,
    TimeZoneSidKey='UTC', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
insert member;
System.assertNotEquals(null, [SELECT UserRoleId FROM User WHERE Id=:member.Id].UserRoleId);
`

func TestPortalInsertPreservesImportedGroups(t *testing.T) {
	executeUserSetup(t, insertPlusUser, "Group")
}

func TestUserSetupPreservesImportedRows(t *testing.T) {
	t.Run("portal", func(t *testing.T) {
		executeUserSetup(t, insertPlusUser+`
Id role = [SELECT UserRoleId FROM User WHERE Id=:member.Id].UserRoleId;
System.assertEquals(2, [SELECT count() FROM Group WHERE RelatedId=:role]);
System.assertEquals(1, [SELECT count() FROM AccountShare WHERE UserOrGroupId=:member.Id AND RowCause='PortalImplicit']);
`, "Group", "UserRole", "AccountShare", "UserLogin", "PermissionSetAssignment")
	})
	t.Run("role", func(t *testing.T) {
		executeUserSetup(t, `
UserRole r = new UserRole(Name='New role', DeveloperName='NewRole');
insert r;
System.assertEquals(2, [SELECT count() FROM Group WHERE RelatedId=:r.Id]);
`, "Group")
	})
	t.Run("runAs", func(t *testing.T) {
		executeUserSetup(t, `
Profile p = [SELECT Id FROM Profile WHERE Name='System Administrator' LIMIT 1];
User u = new User(ProfileId=p.Id, LastName='New', Alias='added');
System.runAs(u) {
    System.assertEquals('New', [SELECT LastName FROM User WHERE Id=:u.Id].LastName);
    System.assertEquals(1, [SELECT count() FROM PermissionSetAssignment WHERE AssigneeId=:u.Id]);
}
`, "User", "PermissionSetAssignment")
	})
}
