package gladecli

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A class saved through the Tooling API is staged in the project while the
// server runs and removed when it ends.
func TestDevLWCWithDatabaseLeavesNoStagedClasses(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	dbPath := filepath.Join(root, ".glade", "envs", "lwc.sqlite")
	store, org, err := openDBStore(nil, dbPath, root)
	if err != nil {
		t.Fatal(err)
	}
	org.Metadata.ToolingRecords = []storage.SavedToolingRecord{{
		Object: "ApexClass", Name: "SavedByTooling", ID: "01p000000000901", APIVersion: "65.0",
		Body: []byte("public class SavedByTooling {}"),
	}}
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	staged := func() []string {
		t.Helper()
		found, err := filepath.Glob(filepath.Join(root, ".glade-apex-*"))
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	opener := func(string) error {
		if got := staged(); len(got) != 1 {
			t.Errorf("staged class folders while the server runs = %v, want one", got)
		}
		cancel()
		return nil
	}
	args := []string{"--project", root, "--addr", "127.0.0.1:0", "--db", dbPath, "--open"}
	if err := runDevLWCWithOpenURL(ctx, args, &bytes.Buffer{}, &bytes.Buffer{}, opener); err != nil {
		t.Fatal(err)
	}
	if got := staged(); len(got) != 0 {
		t.Fatalf("staged class folders left behind: %v", got)
	}
}
