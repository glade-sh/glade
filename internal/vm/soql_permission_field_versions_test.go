package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestVersionedPermissionQueryPreservesExecutionCache(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	storage.EnsureDeterministicPlatformData(&org)
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "68.0"}

	const subscriber = "PermissionsAccessSubscriber"
	if _, ok := storage.StandardAPI68DescribeFields("P0", "Profile", true)[subscriber]; !ok {
		t.Fatal("test requires a permission field supplied by the sidecar")
	}
	if _, ok := storage.ResolveFieldName(org.Objects["Profile"].Definition, org.Namespace, subscriber); ok {
		t.Fatal("test requires a sidecar field missing from the live Profile definition")
	}

	run := func(source string) {
		t.Helper()
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.ExecuteInClass(program, "PermissionQueryProbe"); err != nil {
			t.Fatal(err)
		}
	}

	machine.soqlExecutionCache = nil
	run(`
Id id = UserInfo.getProfileId();
List<Profile> rows = Database.query('SELECT Id FROM Profile WHERE Id = :id');
System.assertEquals(1, rows.size());
System.assertEquals(id, rows[0].Id);
`)
	if machine.soqlExecutionCache == nil {
		t.Fatal("Id-only query bypassed the live org's execution cache")
	}

	run(`
Id id = UserInfo.getProfileId();
List<Profile> rows = Database.query('SELECT Id FROM Profile WHERE Id = :id AND PermissionsAccessSubscriber = false');
System.assertEquals(1, rows.size());
rows = Database.query('SELECT PermissionsAccessSubscriber FROM Profile WHERE Id = :id');
System.assertEquals(false, rows[0].get('PermissionsAccessSubscriber'));
List<Profile> standardRows = Database.query('SELECT FIELDS(STANDARD) FROM Profile WHERE Id = :id');
System.assertEquals(1, standardRows.size());
System.assertEquals(rows[0].get('PermissionsAccessSubscriber'), standardRows[0].get('PermissionsAccessSubscriber'));
`)
	if _, ok := storage.ResolveFieldName(org.Objects["Profile"].Definition, org.Namespace, subscriber); ok {
		t.Fatal("query added a sidecar field to the live Profile definition")
	}
}
