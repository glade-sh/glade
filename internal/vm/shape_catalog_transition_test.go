package vm

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// P4 includes Account.IsCustomerPortal with Communities enabled.
func TestPortalDescribeAfterCommunitiesFixture(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if err := storage.ApplyFixture(&org, storage.Fixture{Org: storage.FixtureOrg{Features: []string{"Communities", "NetworksEnabled"}}}); err != nil {
		t.Fatal(err)
	}
	checkPortalFieldAtCapturedAPIs(t, org)
}

// P11 includes Account.IsCustomerPortal even if the persisted project marker is stale.
func TestPortalDescribeAfterReopeningEnterpriseSQLite(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
	org.Features = append(org.Features, project.PlainDeveloperDescribeShape)
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	org, err = db.Load()
	if err != nil {
		t.Fatal(err)
	}
	checkPortalFieldAtCapturedAPIs(t, org)
}

func checkPortalFieldAtCapturedAPIs(t *testing.T, org storage.OrgState) {
	t.Helper()
	machine := New(nil)
	machine.SetOrg(&org)
	for _, api := range []string{"62.0", "67.0"} {
		probe, err := CompileAnonymousWithOptions("System.assert(Account.SObjectType.getDescribe().fields.getMap().containsKey('IsCustomerPortal'));", CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(probe); err != nil {
			t.Errorf("%s: %v", api, err)
		}
	}
}

func TestDeveloperDescribeKeepsUnrelatedProjectSetting(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	if !slices.Contains(org.Features, project.PlainDeveloperDescribeShape) {
		t.Error("unrelated Developer setting removed the persisted describe policy")
	}
	machine := New(nil)
	machine.SetOrg(&org)
	if !machine.hasPlainDeveloperDescribeShape() {
		t.Error("unrelated Developer setting disabled the retained describe policy")
	}
}
