package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Asking a flag on an existing describe should cost less than copying the
// profile's permission set and all its object and field rows.
func TestActivityDescribePermissionCost(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	sets := org.Objects["PermissionSet"]
	sets.Definition.Metadata = map[string]string{storage.ProjectPermissionFiles: "true"}
	org.Objects["PermissionSet"] = sets
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetRequestAccess(true)
	machine.executionUser = Object("User")
	machine.currentMethod.APIVersion = "62.0"
	const profile = "Standard User"
	for id, row := range org.Objects["Profile"].Records {
		if storage.ProfileName(row) == profile {
			machine.executionUser.Fields["ProfileId"] = String(string(id))
			break
		}
	}
	if machine.currentUserProfileName(machine.executionUser) != profile {
		t.Fatal("missing Standard User")
	}
	clone := testing.AllocsPerRun(3, func() {
		if _, found := storage.SeededProfilePermissions(profile); !found {
			t.Fatal("missing profile inventory")
		}
	})
	for _, name := range []string{"Task", "Event"} {
		t.Run(name, func(t *testing.T) {
			describe := describeKeptObject(t, machine, name)
			if describe.Fields["name"].Text != name {
				t.Fatalf("missing %s describe", name)
			}
			cost := testing.AllocsPerRun(200, func() {
				value, ok, err := machine.callDescribeMember(describe, "isAccessible", nil, &Result{})
				if err != nil || !ok || !value.Bool {
					t.Fatalf("isAccessible = %v, handled = %v, error = %v", value.Bool, ok, err)
				}
			})
			t.Logf("allocations per flag %.0f, full inventory %.0f", cost, clone)
			if cost >= clone/2 {
				t.Errorf("one flag costs at least half a profile inventory")
			}
		})
	}
}
