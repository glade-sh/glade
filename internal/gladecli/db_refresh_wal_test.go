package gladecli

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDBCapabilityRefreshPreservesCommittedWALDeletion(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: []\n")
	path := filepath.Join(root, "org.sqlite")
	seed := filepath.Join(root, "seed.json")
	const id storage.ID = "001000000000001"
	writeTestFile(t, seed, `{"objects":[{"name":"Account","records":[{"id":"`+string(id)+`"}]}]}`)
	dbUpgradeRunner(t, root, path)("seed", seed)

	writer, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	var mode string
	if err := writer.QueryRow("pragma journal_mode = wal").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal mode = %q, want wal (error %v)", mode, err)
	}
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	tx, err := writer.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("delete from records where object_name = 'Account' and id = ?", id); err != nil {
		t.Fatal(err)
	}

	// Inspect starts with a snapshot from before the pending writer commits.
	current, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, present := current.Objects["Account"].Records[id]; !present {
		t.Fatal("WAL snapshot did not contain the pending deletion")
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	const feature = "EnableSetPasswordInApi"
	writeTestFile(t, config, "org:\n  features: ["+feature+"]\n")
	projectOrg, binding, ok, err := projectOrgAndDBBinding(root)
	if err != nil || !ok {
		t.Fatalf("load project binding: found %v, error %v", ok, err)
	}
	stored, bound, err := store.ProjectBinding()
	if err != nil || stored.SchemaFingerprint != binding.SchemaFingerprint {
		t.Fatalf("expected matching structural fingerprints, error %v", err)
	}
	refreshed, err := validateDBProjectBinding(store, path, root, stored, bound, binding, current, projectOrg, false)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.HasFeature(feature) {
		t.Fatal("saved capability profile did not refresh")
	}
	if _, present := saved.Objects["Account"].Records[id]; present {
		t.Fatal("capability refresh restored a committed deletion")
	}
	if _, present := refreshed.org.Objects["Account"].Records[id]; present {
		t.Fatal("capability refresh returned a deleted row")
	}
}
