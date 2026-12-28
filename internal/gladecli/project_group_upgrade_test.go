package gladecli

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestReopenUnmarkedProjectGroups(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../apextest/testdata/conformance/no_rows_visibility/project")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "project.db")
	store, org, err := openDBStore(io.Discard, path, root)
	if err != nil {
		t.Fatal(err)
	}
	// Earlier project loads wrote the fields without their original values.
	groups := org.Objects["Group"]
	var id storage.ID
	for key, row := range groups.Records {
		if row.Fields["DeveloperName"].String == "ProbeTarget" {
			id = key
			row.InsertDefaults = nil
			groups.PutRecord(key, row)
		}
	}
	if id == "" {
		t.Fatal("missing public group")
	}
	org.Objects["Group"] = groups
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "force-app/main/default/groups/ProbeTarget.group-meta.xml")
	for _, label := range []string{"Changed", "Renamed"} {
		writeTestFile(t, file, "<Group><name>"+label+"</name><doesIncludeBosses>true</doesIncludeBosses></Group>")
		store, org, err = openDBStore(io.Discard, path, root)
		if err != nil {
			t.Fatal(err)
		}
		group := org.Objects["Group"].Records[id]
		if group.Fields["Name"].String != label || !group.Fields["DoesIncludeBosses"].Boolean {
			t.Errorf("reopening left stale project settings for %s", label)
		}
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// The previous release saved project groups without per-field defaults.
func TestProjectGroupUpgradeRefreshesManagerAccess(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join("..", "apextest", "testdata", "conformance", "no_rows_visibility", "project")
	if err := os.CopyFS(root, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "upgrade.db")
	store, org, err := openDBStore(io.Discard, path, root)
	if err != nil {
		t.Fatal(err)
	}
	groups := org.Objects["Group"]
	var target storage.ID
	for id, row := range groups.Records {
		if row.Fields["DeveloperName"].String == "ProbeTarget" {
			if row.Fields["DoesIncludeBosses"].Boolean {
				t.Fatal("project control already includes managers")
			}
			target = id
			row.InsertDefaults = nil
			groups.PutRecord(id, row)
		}
	}
	if target == "" {
		t.Fatal("missing project group")
	}
	org.Objects["Group"] = groups
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "force-app/main/default/groups/ProbeTarget.group-meta.xml")
	for _, flag := range []string{"true", "false"} {
		writeTestFile(t, file, "<Group><name>Changed</name><doesIncludeBosses>"+flag+"</doesIncludeBosses></Group>")
		store, org, err = openDBStore(io.Discard, path, root)
		if err != nil {
			t.Fatal(err)
		}
		got := org.Objects["Group"].Records[target]
		if got.Fields["Name"].String != "Changed" || got.Fields["DoesIncludeBosses"].Boolean != (flag == "true") {
			t.Errorf("upgrade: label %q, manager access %v, want Changed and %s", got.Fields["Name"].String, got.Fields["DoesIncludeBosses"].Boolean, flag)
		}
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
