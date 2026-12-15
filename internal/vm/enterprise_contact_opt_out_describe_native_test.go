package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestEnterpriseAdministratorContactDoNotCallNativeConformance(t *testing.T) {
	// P11/api{62,67}/default/apex-fields.tsv reports accessible=true in
	// the default administrator's anonymous Apex describe.
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
			storage.EnsureStandardObject(&org, "Contact")
			storage.EnsureDeterministicPlatformData(&org)
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`System.debug(Schema.SObjectType.Contact.fields.DoNotCall.getDescribe().isAccessible());`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1 || result.Debug[0] != "true" {
				t.Fatalf("Contact.DoNotCall isAccessible=%v, native=true", result.Debug)
			}
		})
	}
}

func TestEnterpriseContactDoNotCallPreservesExplicitGrantCheck(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "58.0"
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
	storage.EnsureStandardObject(&org, "Contact")
	storage.EnsureDeterministicPlatformData(&org)
	users := org.Objects["User"].Records
	admin := users[storage.DefaultUserID].Clone()
	admin.ID = "005000000000091"
	users[admin.ID] = admin

	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentUser(admin)
	if got := machine.currentUserProfileName(machine.fieldPermissionPrincipal()); got != "System Administrator" {
		t.Fatal("expected a System Administrator")
	}
	if machine.currentUserFieldPermission("Contact", "DoNotCall", "isAccessible") {
		t.Fatal("an additional administrator received field access without a grant")
	}
}
