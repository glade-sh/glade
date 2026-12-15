package storage

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestAPI68AdministratorPermissionSetSeedMigration(t *testing.T) {
	const workCalibration = "PermissionsWorkCalibrationUser"
	for _, tc := range []struct {
		name string
		edit func(*Record)
		want bool
	}{
		{name: "untouched base seed", want: true},
		{name: "untouched legacy label", edit: func(set *Record) {
			set.Fields["label"] = set.Fields["Label"]
			delete(set.Fields, "Label")
		}, want: true},
		{name: "edited legacy label", edit: func(set *Record) {
			set.Fields["label"] = StringValue("Local administrator")
			delete(set.Fields, "Label")
		}},
		{name: "edited seed", edit: func(set *Record) { set.Fields["Label"] = StringValue("Local administrator") }},
		{name: "explicit false", edit: func(set *Record) { set.Fields[fieldServiceAccessPermission] = BooleanValue(false) }},
		{name: "explicit null", edit: func(set *Record) { set.ExplicitNulls = map[string]bool{workCalibration: true} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := NewOrgState()
			org.APIVersion = "68.0"
			// Seed before choosing the captured Developer shape. Removing the
			// single newly seeded flag restores the base PermissionSet fields.
			EnsureDeterministicPlatformData(&org)
			var id ID
			for candidate, set := range org.Objects["PermissionSet"].Records {
				if set.Fields["IsOwnedByProfile"].Boolean && IDsEqual(set.Fields["ProfileId"].ID, DefaultProfileID) {
					id = candidate
					break
				}
			}
			if id == "" {
				t.Fatal("administrator PermissionSet missing")
			}
			sets, _ := EnsureMutableObjectRecords(&org, "PermissionSet")
			legacy := sets.Records[id].Clone()
			if _, exists := legacy.Fields[workCalibration]; exists {
				t.Fatalf("legacy seed unexpectedly contains %s", workCalibration)
			}
			delete(legacy.Fields, fieldServiceAccessPermission)
			if tc.edit != nil {
				tc.edit(&legacy)
			}
			sets.PutRecord(id, legacy)
			ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
			EnsureDeterministicPlatformData(&org)
			first := org.Objects["PermissionSet"].Records[id].Clone()
			// subscriber-query/inventory.json records this PermissionSet flag as true.
			if got, exists := first.Fields[workCalibration]; exists != tc.want || (exists && (got.Kind != ValueBoolean || !got.Boolean)) {
				t.Errorf("first initialization: %s=%+v present=%t, want present=%t and true if present", workCalibration, got, exists, tc.want)
			}
			label, _ := first.GetField("Label")
			if tc.name == "edited legacy label" && label.String != "Local administrator" {
				t.Errorf("first initialization changed the stored label: %q", label.String)
			}
			EnsureDeterministicPlatformData(&org)
			if second := org.Objects["PermissionSet"].Records[id]; !reflect.DeepEqual(first, second) {
				t.Errorf("second initialization changed the administrator PermissionSet: %s=%t", workCalibration, second.Fields[workCalibration].Boolean)
			}
		})
	}
}

func TestDeveloperAdministratorPermissionInventorySeedMigration(t *testing.T) {
	const field = "PermissionsViewFlowUsageAndFlowEventData"
	org := NewOrgState()
	org.APIVersion = "50.0"
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	EnsureDeterministicPlatformData(&org)

	assertReseed := func(object string, id ID) {
		t.Helper()
		state, _ := EnsureMutableObjectRecords(&org, object)
		record := state.Records[id].Clone()
		delete(record.Fields, field)
		const priorGrant = "PermissionsWorkCalibrationUser"
		record.Fields[strings.ToLower(priorGrant)] = record.Fields[priorGrant]
		delete(record.Fields, priorGrant)
		state.PutRecord(id, record)
		EnsureDeterministicPlatformData(&org)
		value, found := org.Objects[object].Records[id].GetField(field)
		if !found || value.Kind != ValueBoolean || !value.Boolean {
			t.Errorf("%s: prior untouched seed has %s=%v, present=%t; want true", object, field, value, found)
		}
	}

	var setID ID
	for id, set := range org.Objects["PermissionSet"].Records {
		if set.Fields["IsOwnedByProfile"].Boolean && IDsEqual(set.Fields["ProfileId"].ID, DefaultProfileID) {
			setID = id
			break
		}
	}
	if setID == "" {
		t.Fatal("administrator permission set missing")
	}
	assertReseed("Profile", DefaultProfileID)
	assertReseed("PermissionSet", setID)
}

func TestSQLiteReseedPreservesAdministratorPermissionOverrides(t *testing.T) {
	const field = "PermissionsWorkCalibrationUser"
	const clearedField = "PermissionsViewSetupAuditTrail"
	alias := strings.ToLower(field)
	clearedAlias := strings.ToLower(clearedField)
	org := NewOrgState()
	org.APIVersion = "68.0"
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	EnsureDeterministicPlatformData(&org)

	var setID ID
	for id, set := range org.Objects["PermissionSet"].Records {
		if set.Fields["IsOwnedByProfile"].Boolean && IDsEqual(set.Fields["ProfileId"].ID, DefaultProfileID) {
			setID = id
			break
		}
	}
	if setID == "" {
		t.Fatal("administrator permission set missing")
	}
	records := map[string]ID{"Profile": DefaultProfileID, "PermissionSet": setID}
	for object, id := range records {
		state, _ := EnsureMutableObjectRecords(&org, object)
		record := state.Records[id].Clone()
		if got := record.Fields[field]; got.Kind != ValueBoolean || !got.Boolean {
			t.Fatalf("%s.%s fresh Developer default = %+v, want true", object, field, got)
		}
		if object == "PermissionSet" {
			for _, key := range []string{"IsOwnedByProfile", "ProfileId"} {
				record.Fields[strings.ToLower(key)] = record.Fields[key]
				delete(record.Fields, key)
			}
		}
		delete(record.Fields, field)
		record.Fields[alias] = BooleanValue(false)
		delete(record.Fields, clearedField)
		record.ExplicitNulls = map[string]bool{clearedAlias: true}
		if object == "Profile" {
			delete(record.Fields, "UserType")
			record.ExplicitNulls["UserType"] = true
		}
		state.PutRecord(id, record)
	}

	store, err := OpenSQLite(filepath.Join(t.TempDir(), "org.sqlite"))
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
	EnsureDeterministicPlatformData(&reloaded)

	for object, id := range records {
		record := reloaded.Objects[object].Records[id]
		if object == "Profile" {
			if _, supplied := record.GetField("UserType"); supplied || !record.HasExplicitNull("UserType") {
				t.Error("reseed replaced the explicitly cleared profile user type")
			}
		}
		if object == "PermissionSet" && (!record.Fields["IsOwnedByProfile"].Boolean || !IDsEqual(record.Fields["ProfileId"].ID, DefaultProfileID)) {
			t.Error("reseed lost the administrator profile ownership link")
		}
		if got, exists := record.GetField(field); !exists || got.Kind != ValueBoolean || got.Boolean {
			t.Errorf("%s.%s after reseed = %+v, want stored false", object, field, got)
		}
		if !record.HasExplicitNull(clearedField) {
			t.Errorf("%s lost the explicit null for %s", object, clearedField)
		}
		if _, exists := record.GetField(clearedField); exists {
			t.Errorf("%s reseeded a value for explicitly cleared %s", object, clearedField)
		}
	}
}

// profile_permissions_system_administrator/org.tsv at API 51.0 records both
// grants in Developer with Person Accounts.
func TestSQLiteReadOnlyLegacyAdministratorGrants(t *testing.T) {
	const field = "PermissionsWorkCalibrationUser"
	org := NewOrgState()
	org.APIVersion = "51.0"
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "PersonAccounts"})
	EnsureDeterministicPlatformData(&org)
	set, ok := SeededProfilePermissions("System Administrator")
	if !ok {
		t.Fatal("missing administrator permission set")
	}
	objects := map[string]ID{"Profile": DefaultProfileID, "PermissionSet": set.Set.ID}
	for object, id := range objects {
		state, _ := EnsureMutableObjectRecords(&org, object)
		record := state.Records[id].Clone()
		if value, exists := record.GetField(field); !exists || value.Kind != ValueBoolean || !value.Boolean {
			t.Fatalf("fresh %s.%s = %+v, want true", object, field, value)
		}
		for _, grant := range developerAdditionalAdministratorPermissions {
			delete(record.Fields, grant)
		}
		state.PutRecord(id, record)
	}
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	assertGrants := func(loaded OrgState) {
		t.Helper()
		for object, id := range objects {
			if value, exists := loaded.Objects[object].Records[id].GetField(field); !exists || value.Kind != ValueBoolean || !value.Boolean {
				t.Errorf("reopened %s.%s = %+v, want true", object, field, value)
			}
		}
	}
	readonly, err := OpenSQLite("file:" + path + "?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer readonly.Close()
	loaded, err := readonly.LoadForSave()
	if err != nil {
		t.Fatal(err)
	}
	assertGrants(loaded)
	if err := readonly.SaveIfChanged(loaded); err != nil {
		t.Fatalf("unchanged read-only save: %v", err)
	}
	loaded.IDSequences["Account"]++
	if err := readonly.SaveIfChanged(loaded); err == nil {
		t.Fatal("changed read-only save succeeded")
	}
	store, err = OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	loaded, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	assertGrants(loaded)

	before := loaded.Clone()
	profiles, _ := EnsureMutableObjectRecords(&loaded, "Profile")
	profile := profiles.Records[DefaultProfileID].Clone()
	profile.Fields[field] = BooleanValue(false)
	profiles.PutRecord(DefaultProfileID, profile)
	if err := store.SaveDelta(before, loaded); err != nil {
		t.Fatal(err)
	}
	loaded, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if value, exists := loaded.Objects["Profile"].Records[DefaultProfileID].GetField(field); !exists || value.Kind != ValueBoolean || value.Boolean {
		t.Fatalf("saved Profile override = %+v, want false", value)
	}
}

func TestSQLiteLegacyAdministratorGrantsKeepDeletedSeedUnchanged(t *testing.T) {
	const field = "PermissionsWorkCalibrationUser"
	org := NewOrgState()
	org.APIVersion = "51.0"
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "PersonAccounts"})
	EnsureDeterministicPlatformData(&org)
	profiles, _ := EnsureMutableObjectRecords(&org, "Profile")
	record := profiles.Records[DefaultProfileID].Clone()
	for _, grant := range developerAdditionalAdministratorPermissions {
		delete(record.Fields, grant)
	}
	record.System.IsDeleted = true
	profiles.PutRecord(DefaultProfileID, record)
	store, err := OpenSQLite(filepath.Join(t.TempDir(), "legacy.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	record = loaded.Objects["Profile"].Records[DefaultProfileID]
	if !record.System.IsDeleted {
		t.Fatal("legacy administrator deletion was lost")
	}
	if _, exists := record.GetField(field); exists {
		t.Fatalf("reopen granted %s to a deleted administrator seed", field)
	}
}
