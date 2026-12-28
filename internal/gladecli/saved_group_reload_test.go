package gladecli

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSavedGroupSurvivesProjectReopen(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join("..", "apextest", "testdata", "conformance", "no_rows_visibility", "project")
	if err := os.CopyFS(root, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "saved.db")
	store, org, err := openDBStore(io.Discard, path, root)
	if err != nil {
		t.Fatal(err)
	}
	groups := org.Objects["Group"]
	var original storage.ID
	for id, row := range groups.Records {
		if row.Fields["DeveloperName"].String == "ProbeOrigin" {
			original = id
			break
		}
	}
	if original == "" {
		t.Fatal("missing declared group")
	}
	groups.DeleteRecord(original)
	org.Objects["Group"] = groups
	imported := storage.ID(storage.ID18("00G00000000000B"))
	fixture := storage.NewFixture()
	fixture.Objects = []storage.FixtureObject{{Name: "Group", Records: []storage.FixtureRecord{
		{ID: imported, Fields: map[string]storage.Value{
			"DeveloperName": storage.StringValue("ProbeOrigin"), "Type": storage.StringValue("Regular"),
			"Name": storage.StringValue("Saved label"), "DoesIncludeBosses": storage.BooleanValue(true),
		}},
	}}}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	writeTestFile(t, filepath.Join(root, "force-app/main/default/groups/Extra.group-meta.xml"), `<Group><name>Extra</name><doesIncludeBosses>false</doesIncludeBosses></Group>`)
	store, org, err = openDBStore(io.Discard, path, root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(saved.Objects["PrivateProbe__c"].Definition.OwnerSharingRules); got != 2 {
		t.Fatalf("reloaded %d rules", got)
	}
	var extra, matches int
	for id, row := range saved.Objects["Group"].Records {
		switch row.Fields["DeveloperName"].String {
		case "ProbeOrigin":
			matches++
			if id != imported || row.Fields["Name"].String != "Saved label" || !row.Fields["DoesIncludeBosses"].Boolean {
				t.Error("reloading owner sharing rules replaced saved group settings")
			}
		case "Extra":
			extra++
		}
	}
	if matches != 1 || extra != 1 {
		t.Fatalf("saved group count %d, new group count %d", matches, extra)
	}
}
