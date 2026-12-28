package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Imported records can retain either spelling of an Id independently.
func TestCommunityHomeLookupInsert(t *testing.T) {
	const contact = "003000000000aBC"
	for _, pair := range []struct{ name, stored, link string }{
		{"expanded", contact, storage.ID18(contact)},
		{"shortened", storage.ID18(contact), contact},
		{"same", contact, contact},
	} {
		t.Run(pair.name, func(t *testing.T) {
			m := recordSharingControlMachine(t, "ReadWrite")
			account := m.Org.Objects["Account"]
			account.Definition.ExternalSharingModel = "Private"
			var home storage.ID
			for id, row := range account.Records {
				home = id
				row.System.OwnerID = storage.ID(keptUser)
				account.PutRecord(id, row)
				break
			}
			if home == "" || storage.IDsEqual(storage.ID(keptUser), storage.ID(m.currentUserID())) {
				t.Fatal("missing private home account")
			}
			m.Org.Objects["Account"] = account
			storage.EnsureStandardObject(m.Org, "Contact")
			keptPut(m, "Contact", pair.stored, map[string]storage.Value{"AccountId": storage.IDValue(home)})
			m.testContext.CurrentUser.Fields["UserType"] = String("CspLitePortal")
			m.testContext.CurrentUser.Fields["ContactId"] = String(pair.link)
			widgets := m.Org.Objects["Widget__c"]
			widgets.Definition.Fields["Home__c"] = storage.Field{APIName: "Home__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}}
			m.Org.Objects["Widget__c"] = widgets
			row := Object("Widget__c")
			row.Fields["Name"] = String("Item")
			row.Fields["Home__c"] = String(string(home))
			results, err := m.applyDMLWithAccessPolicy("insert", row, true, "", dml.Options{}, &Result{}, true, true, "SYSTEM_MODE", 0)
			if err != nil || len(results) != 1 || !results[0].Success {
				t.Fatalf("home insert: %v, %v", results, err)
			}
			saved := m.Org.Objects["Widget__c"].Records[results[0].ID]
			if !storage.IDsEqual(saved.Fields["Home__c"].ID, home) {
				t.Fatal("home link was not saved")
			}
		})
	}
}

func activityGroupMachine(t *testing.T, groupLink, setLink string, removed bool) *VM {
	t.Helper()
	m := objectDenialRouteVM(t, "67.0")
	sets := m.Org.Objects["PermissionSet"]
	sets.Definition.Metadata = map[string]string{storage.ProjectPermissionFiles: "true"}
	m.Org.Objects["PermissionSet"] = sets
	const group, set, component = "0PG000000000aBC", "0PS000000000dEF", "0Pc000000000gHI"
	keptPut(m, "PermissionSet", set, map[string]storage.Value{"PermissionsEditTask": storage.BooleanValue(true)})
	keptPut(m, "PermissionSetGroup", group, map[string]storage.Value{"Status": storage.StringValue("Updated")})
	keptPut(m, "PermissionSetGroupComponent", component, map[string]storage.Value{
		"PermissionSetGroupId": storage.IDValue(storage.ID(groupLink)),
		"PermissionSetId":      storage.IDValue(storage.ID(setLink)),
	})
	keptPut(m, "PermissionSetAssignment", "0Pa000000000jKL", keptAssignment(m.currentUserID(), "", group))
	if removed {
		components := m.Org.Objects["PermissionSetGroupComponent"]
		row := components.Records[component]
		row.System.IsDeleted = true
		components.PutRecord(component, row)
		m.Org.Objects["PermissionSetGroupComponent"] = components
	} else {
		const profile = "00e000000000mNO"
		keptPut(m, "Profile", profile, map[string]storage.Value{
			"Name":          storage.StringValue("ActivityNeither"),
			"UserLicenseId": storage.IDValue(storage.DefaultSalesforceLicenseID),
		})
		m.executionUser.Fields["ProfileId"] = String(profile)
	}
	return m
}

func TestRemovedActivityGroupComponent(t *testing.T) {
	m := activityGroupMachine(t, "0PG000000000aBC", "0PS000000000dEF", true)
	program, err := CompileAnonymous("System.assertEquals(false, Task.SObjectType.getDescribe().isCreateable(), 'removed Task grant');")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = m.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestActivityGroupReferenceForms(t *testing.T) {
	const group, set = "0PG000000000aBC", "0PS000000000dEF"
	for _, pair := range []struct{ name, group, set string }{
		{"expandedSet", group, storage.ID18(set)},
		{"expandedGroup", storage.ID18(group), set},
		{"both", storage.ID18(group), storage.ID18(set)},
		{"same", group, set},
	} {
		t.Run(pair.name, func(t *testing.T) {
			m := activityGroupMachine(t, pair.group, pair.set, false)
			program, err := CompileAnonymous("System.assertEquals(true, Task.SObjectType.getDescribe().isCreateable(), 'live Task grant');")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = m.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A grant can have a short parent key even when the set was imported
// under its long key. Both the indexes and a direct scan must find it.
func TestPermissionParentIdentity(t *testing.T) {
	const set = "0PS000000000dEF"
	long := storage.ID18(set)
	for _, pair := range []struct{ name, parent, source string }{
		{"short", set, long}, {"long", long, set},
	} {
		t.Run(pair.name, func(t *testing.T) {
			org, user := permissionAugmentOrg(t)
			grantAccountRows(&org, pair.parent, true)
			m := New(nil)
			m.SetOrg(&org)
			m.executionUser = user
			keptPut(m, "PermissionSet", pair.source, map[string]storage.Value{"PermissionsEditTask": storage.BooleanValue(true)})
			keptPut(m, "PermissionSetAssignment", "0Pa000000000jKL", keptAssignment(m.currentUserID(), pair.source, ""))
			if !m.recordHasAnyBooleanPermission("PermissionSet", pair.parent, "PermissionsEditTask") {
				t.Error("missing boolean grant")
			}
			if ok, listed := m.explicitFieldPermission(pair.source, "Account", "ShippingStreet", "isUpdateable"); !ok || !listed {
				t.Error("missing field grant")
			}
			if !m.parentHasFieldPermissionsForObject(pair.source, "Account") {
				t.Error("missing field permission parent")
			}
			m.syntheticGrantParents = indexSyntheticGrantParents(m.Org)
			if !m.currentUserObjectRecordGrant("Account", "PermissionsEdit") {
				t.Error("missing record grant")
			}
			if ok, listed := m.explicitObjectPermission(pair.source, "Account", "isUpdateable"); !ok || !listed {
				t.Error("missing object grant")
			}
			if m.recordHasAnyBooleanPermission("PermissionSet", "0PS000000000Def", "PermissionsEditTask") {
				t.Error("case-sensitive Id matched another set")
			}
		})
	}
}

func TestActivityProfileReferenceForms(t *testing.T) {
	const profile = "00e000000000mNO"
	m := activityGroupMachine(t, "0PG000000000aBC", "0PS000000000dEF", false)
	keptPut(m, "Profile", profile, map[string]storage.Value{
		"Name":                 storage.StringValue("ActivityNeither"),
		"UserLicenseId":        storage.IDValue(storage.ID(storage.ID18(storage.DefaultSalesforceLicenseID))),
		"PermissionsEditEvent": storage.BooleanValue(true),
	})
	m.executionUser.Fields["ProfileId"] = String(storage.ID18(profile))
	if !m.profileHasLicense(storage.ID18(profile), "Salesforce") {
		t.Error("missing profile license")
	}
	if !m.currentUserHasAnyPermission("PermissionsEditEvent") {
		t.Error("missing profile grant")
	}
}
