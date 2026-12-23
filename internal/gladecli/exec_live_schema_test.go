package gladecli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestExecSQLiteOnlyAnonymousFieldAdmission(t *testing.T) {
	const family = "../apextest/testdata/conformance/admin_optional_field_api_matrix"
	source, err := os.ReadFile(filepath.Join(family, "anon/static_soql.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		granted bool
	}{
		{name: "granted", granted: true},
		{name: "denied"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			metadata := filepath.Join(root, "project")
			if err := os.CopyFS(metadata, os.DirFS(filepath.Join(family, "project"))); err != nil {
				t.Fatal(err)
			}
			if !tc.granted {
				if err := os.Remove(filepath.Join(metadata, "force-app/main/default/permissionsets/CapFls.permissionset-meta.xml")); err != nil {
					t.Fatal(err)
				}
			}
			p, err := project.Load(metadata)
			if err != nil {
				t.Fatal(err)
			}
			org := apextest.OrgFromIndex(buildProjectIndex(p))
			db := filepath.Join(root, "schema.sqlite")
			store, err := storage.OpenSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Save(org); err != nil {
				_ = store.Close()
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			t.Chdir(t.TempDir())
			err = runExec(t.Context(), []string{"--db", db, "--dry-run", strings.TrimSpace(string(source))}, io.Discard)
			if tc.granted && err != nil {
				t.Fatalf("granted native SOQL should compile: %v", err)
			}
			// admin_optional_field_api_matrix/org.tsv anonNoPermSet soql.
			if !tc.granted && (err == nil || !strings.Contains(err.Error(), "No such column 'Optional__c' on entity 'CapObj__c'.")) {
				t.Fatalf("denied native SOQL should report the field at compile time: %v", err)
			}
			if err := runExec(t.Context(), []string{"--db", db, "--dry-run",
				"Schema.SObjectField required = CapObj__c.Required__c; System.assertEquals('Required__c', required.getDescribe().getName());"}, io.Discard); err != nil {
				t.Fatalf("required field token from SQLite schema: %v", err)
			}
		})
	}
}

func TestExecRejectsAnonymousBeforeSQLiteInitialization(t *testing.T) {
	for _, mode := range []string{"write", "dry-run"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
				`{"sourceApiVersion":"62.0","packageDirectories":[{"path":".","default":true}]}`)
			db := filepath.Join(root, "pending", "org.sqlite")
			args := []string{"--project", root, "--db", db}
			if mode == "dry-run" {
				args = append(args, "--dry-run")
			}
			// Anonymous stringBoolean at API 62.0 in sobject_constructor_values.
			args = append(args, "Contact record=new Contact(HasOptedOutOfEmail='false');")
			err := runExec(t.Context(), args, io.Discard)
			if err == nil || !strings.HasSuffix(err.Error(), "Illegal assignment from String to Boolean") {
				t.Errorf("compile error = %v, want native constructor rejection", err)
			}
			if _, err := os.Stat(filepath.Dir(db)); !os.IsNotExist(err) {
				t.Errorf("stat database directory = %v, want no directory", err)
			}
		})
	}
}

func TestExecFreshSQLiteRejectsUnassignedRecordTypeFieldGrant(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"objects/X__c", "permissionsets"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join(deployedPermissionSetFixture, dir))); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)

	// developer_saved_query/org.tsv: API 65.0, anonymous-inline, zero RTP assignments.
	// Loose metadata uses the default source API of 65.0.
	db := filepath.Join(root, "pending", "org.sqlite")
	err := runExec(t.Context(), []string{"--db", db, `
		X__c x = new X__c(Name = 'a');
		insert x;
		System.debug([SELECT P__c FROM X__c WHERE Id = :x.Id].P__c);
	`}, io.Discard)
	const want = "No such column 'P__c' on entity 'X__c'."
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("exec error = %v, want it to contain %q", err, want)
	}
	if _, err := os.Stat(filepath.Dir(db)); !os.IsNotExist(err) {
		t.Errorf("stat database directory = %v, want no directory", err)
	}
}
