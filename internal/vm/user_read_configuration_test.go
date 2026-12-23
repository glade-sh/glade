package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native query parity is asserted by the 28-cell apextest family. These scope
// controls preserve the existing behavior outside its explicit configuration;
// they do not claim Salesforce answers for the carried configuration twins.
// An unset model reads like Read (STD-OWD native rows).
func TestConfiguredUserReadPermissionScope(t *testing.T) {
	for _, model := range []string{"Read", "", "Private", "ReadWrite", "PublicReadOnly"} {
		t.Run("model/"+model, func(t *testing.T) {
			machine := configuredUserReadMachine(t)
			users := machine.Org.Objects["User"]
			users.Definition.SharingModel = model
			machine.Org.Objects["User"] = users
			if got := machine.currentUserObjectPermission("User", "isAccessible"); got != (model == "Read" || model == "") {
				t.Fatalf("configured %q read=%v", model, got)
			}
		})
	}
	// NATIVE internal/apextest/testdata/conformance/strip_object_access/org.tsv
	// istest 50.0-68.0, MIN User: a Minimum Access user creates and updates User.
	for facet, native := range map[string]bool{"isCreateable": true, "isUpdateable": true, "isDeletable": false} {
		t.Run(facet, func(t *testing.T) {
			if got := configuredUserReadMachine(t).currentUserObjectPermission("User", facet); got != native {
				t.Fatalf("User %s = %v, native %v", facet, got, native)
			}
		})
	}
	t.Run("other-object", func(t *testing.T) {
		machine := configuredUserReadMachine(t)
		if machine.currentUserObjectPermission("Case", "isAccessible") {
			t.Fatal("User read configuration granted Case access")
		}
	})
	// A Guest-type profile is no longer an unobserved actor: native rows give
	// it User read, create and update (testdata/guest_user_contract/org.tsv,
	// API 62.0 and 67.0), asserted in TestGuestUserContractNativeConformance.
	t.Run("guest-observed", func(t *testing.T) {
		machine := configuredUserReadMachine(t)
		profiles := machine.Org.Objects["Profile"]
		profile := profiles.Records["00e000000000002"]
		profile.Fields["UserType"] = storage.StringValue("Guest")
		profiles.Records[profile.ID] = profile
		machine.Org.Objects["Profile"] = profiles
		if !machine.currentUserObjectPermission("User", "isAccessible") {
			t.Fatal("Guest-type profile lost the native User read")
		}
		if machine.currentUserObjectPermission("User", "isDeletable") || machine.currentUserObjectPermission("Case", "isAccessible") {
			t.Fatal("Guest-type profile gained access beyond the native User rows")
		}
	})
	for _, shape := range []string{"external", "missing-user-type", "other-license", "missing-license"} {
		t.Run(shape, func(t *testing.T) {
			machine := configuredUserReadMachine(t)
			profiles := machine.Org.Objects["Profile"]
			profile := profiles.Records["00e000000000002"]
			switch shape {
			case "external":
				profile.Fields["UserType"] = storage.StringValue("CspLitePortal")
			case "missing-user-type":
				delete(profile.Fields, "UserType")
			case "missing-license":
				delete(profile.Fields, "UserLicenseId")
			case "other-license":
				licenses := machine.Org.Objects["UserLicense"]
				id := profile.Fields["UserLicenseId"].ID
				license := licenses.Records[id]
				license.Fields["LicenseDefinitionKey"] = storage.StringValue("Other")
				licenses.Records[id] = license
				machine.Org.Objects["UserLicense"] = licenses
			}
			profiles.Records[profile.ID] = profile
			machine.Org.Objects["Profile"] = profiles
			if machine.currentUserObjectPermission("User", "isAccessible") {
				t.Fatal("unobserved actor configuration gained User access")
			}
		})
	}
}

func TestConfiguredUserReadHonorsExplicitPermissions(t *testing.T) {
	for _, parent := range []string{"00e000000000002", "owned-set"} {
		t.Run(parent, func(t *testing.T) {
			machine := configuredUserReadMachine(t)
			if parent == "owned-set" {
				// The profile-owned set ID is seeded from the captured inventory.
				parent = machine.profileOwnedPermissionSetID("00e000000000002")
				if parent == "" {
					t.Fatal("missing profile-owned permission set")
				}
			}
			if !machine.currentUserObjectPermission("User", "isAccessible") || !machine.currentUserFieldPermission("User", "LastName", "isAccessible") {
				t.Fatal("missing observed User/LastName read")
			}
			seed := storage.NewFixture()
			seed.Objects = []storage.FixtureObject{{Name: "FieldPermissions", Records: []storage.FixtureRecord{{Fields: map[string]storage.Value{
				"ParentId": storage.IDValue(storage.ID(parent)), "SObjectType": storage.StringValue("User"),
				"Field": storage.StringValue("User.LastName"), "PermissionsRead": storage.BooleanValue(false),
			}}}}}
			if err := storage.ApplyFixture(machine.Org, seed); err != nil {
				t.Fatal(err)
			}
			if machine.currentUserFieldPermission("User", "LastName", "isAccessible") {
				t.Fatal("explicit FLS denial was overridden")
			}
			seed.Objects = []storage.FixtureObject{{Name: "ObjectPermissions", Records: []storage.FixtureRecord{{Fields: map[string]storage.Value{
				"ParentId": storage.IDValue(storage.ID(parent)), "SObjectType": storage.StringValue("User"), "PermissionsRead": storage.BooleanValue(false),
			}}}}}
			if err := storage.ApplyFixture(machine.Org, seed); err != nil {
				t.Fatal(err)
			}
			if machine.currentUserObjectPermission("User", "isAccessible") {
				t.Fatal("explicit CRUD denial was overridden")
			}
		})
	}
	t.Run("permission-set-scope", func(t *testing.T) {
		machine := configuredUserReadMachine(t)
		// A scoped set adds to the user's grants (native rows u1ScopedOther and
		// u1ScopedFalse in internal/apextest/testdata/conformance/permission_scope_mute/org.tsv): the observed
		// User read is the user's own grant, so it stays effective. The rows were
		// captured on a custom object, not on User.
		if !machine.currentUserObjectPermissionWithScope("User", "isAccessible", "0PS000000000001") {
			t.Fatal("scoped permission set removed the observed User read")
		}
	})
}

func configuredUserReadMachine(t *testing.T) *VM {
	t.Helper()
	org := testDataOrg()
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureDeterministicPlatformData(&org)
	users := org.Objects["User"]
	users.Definition.SharingModel = "Read"
	org.Objects["User"] = users
	machine := New(nil)
	machine.SetOrg(&org)
	machine.executionUser = Object("User")
	machine.executionUser.Fields["Id"] = String("005000000000099")
	machine.executionUser.Fields["ProfileId"] = String("00e000000000002")
	return machine
}
