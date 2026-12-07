package vm

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestReseedPreservesAdministratorWithLowercaseNameField(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	profiles := org.Objects["Profile"]
	var adminID storage.ID
	for id, record := range profiles.Records {
		if record.Fields["Name"].String == "System Administrator" {
			adminID = id
			record.Fields["name"] = record.Fields["Name"]
			delete(record.Fields, "Name")
			profiles.PutRecord(id, record)
			break
		}
	}
	if adminID == "" {
		t.Fatal("missing seeded administrator profile")
	}
	org.Objects["Profile"] = profiles

	storage.EnsureDeterministicPlatformData(&org)
	var administrators []storage.ID
	for id, record := range org.Objects["Profile"].Records {
		if name, _ := record.GetField("Name"); name.String == "System Administrator" {
			administrators = append(administrators, id)
		}
	}
	if len(administrators) != 1 || administrators[0] != adminID {
		t.Fatalf("administrator profiles after reseed = %v, want [%s]", administrators, adminID)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	if name := machine.currentUserProfileName(machine.defaultTestCurrentUser()); name != "System Administrator" {
		t.Fatalf("default user's profile name = %q, want System Administrator", name)
	}
}

func TestSQLiteReseedPreservesProfilePermissionSetFieldDenial(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	const profileID storage.ID = "00e000000000005" // Standard User
	machine := New(nil)
	machine.SetOrg(&org)
	setID := storage.ID(machine.profileOwnedPermissionSetID(string(profileID)))
	if setID == "" {
		t.Fatal("missing seeded profile-owned permission set")
	}

	sets := org.Objects["PermissionSet"]
	set := sets.Records[setID]
	set.Fields["isownedbyprofile"] = set.Fields["IsOwnedByProfile"]
	set.Fields["profileid"] = set.Fields["ProfileId"]
	delete(set.Fields, "IsOwnedByProfile")
	delete(set.Fields, "ProfileId")
	sets.PutRecord(setID, set)
	org.Objects["PermissionSet"] = sets

	fields := org.Objects["FieldPermissions"]
	const denialID storage.ID = "0FP000000000990"
	fields.PutRecord(denialID, storage.Record{ID: denialID, Object: "FieldPermissions", Fields: map[string]storage.Value{
		"ParentId":        storage.IDValue(setID),
		"SobjectType":     storage.StringValue("User"),
		"Field":           storage.StringValue("User.LastName"),
		"PermissionsRead": storage.BooleanValue(false),
	}})
	org.Objects["FieldPermissions"] = fields

	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "org.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	reloaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	storage.EnsureDeterministicPlatformData(&reloaded)

	machine = New(nil)
	machine.SetOrg(&reloaded)
	machine.SetCurrentUser(storage.Record{ID: "005000000000990", Fields: map[string]storage.Value{
		"ProfileId": storage.IDValue(profileID),
	}})
	if got := machine.profileOwnedPermissionSetID(string(profileID)); got != string(setID) {
		t.Errorf("profile-owned permission set after SQLite reload and reseed = %q, want %q", got, setID)
	}
	if machine.currentUserFieldPermission("User", "LastName", "isAccessible") {
		t.Error("User.LastName is readable despite an explicit profile field denial")
	}
}

func TestProfileNameWithConflictingStoredAliases(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	profiles, _ := storage.EnsureMutableObjectRecords(&org, "Profile")
	const importedID storage.ID = "00e000000000990"
	for _, id := range []storage.ID{storage.DefaultProfileID, importedID} {
		record := storage.Record{ID: id, Object: "Profile", Fields: map[string]storage.Value{}}
		if id == storage.DefaultProfileID {
			record = profiles.Records[id].Clone()
			delete(record.Fields, "Name")
		}
		record.Fields["name"] = storage.StringValue("System Administrator")
		record.Fields["NAME"] = storage.StringValue("Standard User")
		profiles.PutRecord(id, record)
	}
	storage.EnsureDeterministicPlatformData(&org)
	machine := New(nil)
	machine.SetOrg(&org)
	for i := 0; i < 512; i++ {
		if got := machine.currentProfileName(storage.DefaultProfileID); got != "System Administrator" {
			t.Fatalf("seeded profile name on lookup %d = %q, want System Administrator", i+1, got)
		}
		if got := machine.currentProfileName(string(importedID)); got != "" {
			t.Fatalf("imported profile name on lookup %d = %q, want empty", i+1, got)
		}
	}
}
