package gladecli

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDBLegacyAppCountPreservesDeletedSlot(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [AddCustomApps:2]\n")
	path := projectEnvDBPath(root, "dev")
	run := dbUpgradeRunner(t, root, path)
	run("inspect")
	db := openLegacyUpgradeDB(t, path)
	result, err := db.Exec("delete from records where (object_name, id) in (('CustomApplication','02u000000000002'), ('AppMenuItem','0DS000000000002'))")
	if err != nil {
		t.Fatal(err)
	}
	if deleted, err := result.RowsAffected(); err != nil || deleted != 2 {
		t.Fatalf("deleted %d rows, want 2 (error %v)", deleted, err)
	}
	if info := doctorLocalData(root); !info.OK {
		t.Errorf("doctor reported a change for the original configuration: %s", info.Detail)
	}
	run("inspect")
	for object := range map[string]struct{}{"CustomApplication": {}, "AppMenuItem": {}} {
		var rows struct{ TotalSize int }
		decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM "+object), "db query", &rows)
		if rows.TotalSize != 1 {
			t.Errorf("opening the unchanged legacy database left %d %s rows, want 1", rows.TotalSize, object)
		}
	}
}

func TestDBLegacyProjectFeatureRemovalAfterMultipleFixtureShapeChanges(t *testing.T) {
	root := t.TempDir()
	writeProjectWithWidgetField(t, root, "Original__c")
	config := filepath.Join(root, "glade.yml")
	writeTestFile(t, config, "org:\n  features: [PlatformCache]\n")
	path := filepath.Join(root, "org.sqlite")
	run := dbUpgradeRunner(t, root, path)
	seed := filepath.Join(root, "seed.json")
	writeTestFile(t, seed, `{"org":{"features":["ContactsToMultipleAccounts","AddCustomApps:2"]},"objects":[]}`)
	run("seed", seed)
	db := openLegacyUpgradeDB(t, path)
	// This metadata was absent on the release that first wrote legacy bindings.
	if _, err := db.Exec("update org_meta set value = json_remove(value, '$.fixtureFeatures') where key = 'glade.org.metadata'"); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, config, "org:\n  features: []\n")
	for range 2 {
		fixture, err := storage.ReadFixture(bytes.NewReader(run("export")))
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(fixture.Org.Features, "PlatformCache") ||
			!slices.Contains(fixture.Org.Features, "ContactsToMultipleAccounts") ||
			!slices.Contains(fixture.Org.Features, "AddCustomApps") {
			t.Fatalf("expected both fixture capabilities to survive project capability removal, got %v", fixture.Org.Features)
		}
		run("describe", "--json", "AccountContactRelation")
		run("describe", "--json", "CustomApplication")
	}
}
