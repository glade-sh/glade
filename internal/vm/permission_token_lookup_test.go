package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func permissionLookupMachine() *VM {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "68.0"}
	return machine
}

// Every field read asks for the permission token first.
// MERGE-BASE PIN: an allocation count, not a Salesforce behaviour; the field
// inventory has its native rows in permission_fields_by_shape.
func TestPermissionTokenLookupDoesNotAllocateForOtherFields(t *testing.T) {
	machine := permissionLookupMachine()
	for _, name := range [][2]string{{"Account", "Name"}, {"Profile", "Name"}, {"Account", "PermissionsApiEnabled"}} {
		if allocs := testing.AllocsPerRun(100, func() {
			machine.sourcePermissionToken(name[0], name[1])
			machine.permissionToken(name[0], name[1], 68)
		}); allocs != 0 {
			t.Errorf("%s.%s allocated %.0f times", name[0], name[1], allocs)
		}
	}
	if _, known := machine.sourcePermissionToken("profile", "permissionsApiEnabled"); !known {
		t.Error("Profile.PermissionsApiEnabled is not known")
	}
}

func BenchmarkPermissionTokenLookup(b *testing.B) {
	machine := permissionLookupMachine()
	for _, name := range [][2]string{{"Account", "Name"}, {"Profile", "PermissionsApiEnabled"}} {
		b.Run(name[0], func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				machine.sourcePermissionToken(name[0], name[1])
			}
		})
	}
}
