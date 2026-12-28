package gladecli

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestProjectGroupChangesAfterReopen(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join("..", "apextest", "testdata", "conformance", "no_rows_visibility", "project")
	if err := os.CopyFS(root, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "groups.db")
	open := func() (*storage.SQLiteStore, storage.OrgState) {
		t.Helper()
		store, org, err := openDBStore(io.Discard, path, root)
		if err != nil {
			t.Fatal(err)
		}
		return store, org
	}
	save := func(store *storage.SQLiteStore, org storage.OrgState) {
		t.Helper()
		defer store.Close()
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
	}
	store, org := open()
	groups := org.Objects["Group"]
	ids := map[string]storage.ID{}
	for id, row := range groups.Records {
		name := row.Fields["DeveloperName"].String
		ids[name] = id
		switch name {
		case "ProbeOrigin":
			row.Fields["Name"] = storage.StringValue("Saved")
		case "ProbeOriginTwo":
			row.Fields["DoesIncludeBosses"] = storage.BooleanValue(true)
		}
	}
	save(store, org)
	for _, name := range []string{"ProbeTarget", "ProbeOrigin", "ProbeOriginTwo"} {
		if ids[name] == "" {
			t.Fatal("missing original group", name)
		}
		file := filepath.Join(root, "force-app/main/default/groups", name+".group-meta.xml")
		flag := "true"
		if name == "ProbeOriginTwo" {
			flag = "false"
		}
		writeTestFile(t, file, "<Group><name>New label</name><doesIncludeBosses>"+flag+"</doesIncludeBosses></Group>")
	}
	for i := 0; i < 2; i++ {
		store, org = open()
		for _, name := range []string{"ProbeTarget", "ProbeOrigin", "ProbeOriginTwo"} {
			t.Run(name, func(t *testing.T) {
				row := org.Objects["Group"].Records[ids[name]]
				want := "New label"
				if name == "ProbeOrigin" {
					want = "Saved"
				}
				if row.Fields["Name"].String != want || !row.Fields["DoesIncludeBosses"].Boolean {
					t.Errorf("reopen %d: label %q, manager access %t, want %q and true", i+1, row.Fields["Name"].String, row.Fields["DoesIncludeBosses"].Boolean, want)
				}
			})
		}
		save(store, org)
	}
}
