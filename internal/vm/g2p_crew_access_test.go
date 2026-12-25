package vm

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestB2BCrewDirectUserRecordAccessUsesEffectiveGrants(t *testing.T) {
	org, user := permissionAugmentOrg(t)
	storage.ApplyProjectOrgShape(&org, []string{"B2BCommerce", "Communities", "NetworksEnabled", "CommerceEnabled"})
	storage.EnsureStandardObject(&org, "ServiceResource")
	org.APIVersion = "62.0"
	const (
		grantSet = "0PS000000000C01"
		muteSet  = "0PS000000000C02"
		group    = "0PG000000000C01"
		direct   = "0Pa000000000C01"
		grantID  = "110000000000C01"
		muteID   = "110000000000C02"
	)
	resource := org.Objects["ServiceResource"]
	id := storage.ID(resource.Definition.KeyPrefix + "000000000001")
	resource.Records[id] = storage.Record{
		ID: id, Object: "ServiceResource",
		Fields: map[string]storage.Value{"ResourceType": storage.StringValue("C")},
		System: storage.SystemFields{OwnerID: storage.ID(storage.DefaultUserID)},
	}
	permissions := org.Objects["ObjectPermissions"].Records
	grant := storage.Record{
		ID: grantID, Object: "ObjectPermissions",
		Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(grantSet), "SObjectType": storage.StringValue("ServiceResource"),
			"PermissionsRead": storage.BooleanValue(true), "PermissionsEdit": storage.BooleanValue(true),
		},
	}
	permissions[grantID] = grant
	assignSet(&org, direct, grantSet)
	program, err := CompileAnonymous(`
Id uid = UserInfo.getUserId();
Id target = '` + string(id) + `';
UserRecordAccess rights = [SELECT RecordId, HasReadAccess, HasEditAccess, HasDeleteAccess
    FROM UserRecordAccess WHERE UserId = :uid AND RecordId = :target];
System.debug(rights.HasReadAccess);
System.debug(rights.HasEditAccess);
System.debug(rights.HasDeleteAccess);
`)
	if err != nil {
		t.Fatal(err)
	}
	check := func(t *testing.T, read, edit string) {
		t.Helper()
		machine := New(nil)
		machine.SetOrg(&org)
		machine.executionUser = user
		machine.EnableTestContext()
		machine.testContext.RunAsDepth = 1
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{read, edit, "false"}; !reflect.DeepEqual(result.Debug, want) {
			t.Errorf("read/edit/delete = %v, want %v", result.Debug, want)
		}
	}
	t.Run("live grant", func(t *testing.T) {
		check(t, "true", "true")
	})
	t.Run("deleted grant", func(t *testing.T) {
		deleted := grant
		deleted.System.IsDeleted = true
		permissions[grantID] = deleted
		check(t, "false", "false")
		permissions[grantID] = grant
	})
	assignments := org.Objects["PermissionSetAssignment"]
	assignments.DeleteRecord(direct)
	assignments.PutRecord("0Pa000000000C02", storage.Record{
		ID: "0Pa000000000C02", Object: "PermissionSetAssignment",
		Fields: map[string]storage.Value{
			"AssigneeId": storage.IDValue("005000000000998"), "PermissionSetGroupId": storage.IDValue(group),
		},
	})
	org.Objects["PermissionSetAssignment"] = assignments
	org.Objects["MutingPermissionSet"].Records[muteSet] = storage.Record{ID: muteSet, Object: "MutingPermissionSet"}
	components := org.Objects["PermissionSetGroupComponent"].Records
	for id, set := range map[storage.ID]storage.ID{"0PS000000000101": grantSet, "0PS000000000102": muteSet} {
		components[id] = storage.Record{
			ID: id, Object: "PermissionSetGroupComponent",
			Fields: map[string]storage.Value{"PermissionSetGroupId": storage.IDValue(group), "PermissionSetId": storage.IDValue(set)},
		}
	}
	permissions[muteID] = storage.Record{
		ID: muteID, Object: "ObjectPermissions",
		Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(muteSet), "SObjectType": storage.StringValue("ServiceResource"),
			"PermissionsEdit": storage.BooleanValue(true),
		},
	}
	t.Run("muted group edit", func(t *testing.T) {
		check(t, "true", "false")
	})
	t.Run("independent direct grant", func(t *testing.T) {
		assignSet(&org, direct, grantSet)
		check(t, "true", "true")
	})
}
