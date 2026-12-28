package playground

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestWorkspaceReplacementChecksOpenDatabase(t *testing.T) {
	for _, route := range []string{"example", "reference"} {
		t.Run(route, func(t *testing.T) {
			ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			db := filepath.Join(ws.Root, "peer.db")
			store, err := storage.OpenSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			project := t.TempDir()
			writePlaygroundTestFile(t, filepath.Join(project, "anonymous.apex"), "System.debug(1);")
			replace := func() error {
				if route == "example" {
					_, err := ws.LoadExample("trigger-contact-task")
					return err
				}
				_, err := ws.LoadProjectReference(ProjectReference{ID: "local", Name: "Local", Path: project})
				return err
			}
			if err := replace(); err == nil || !strings.Contains(err.Error(), "in use") {
				t.Errorf("replace with open database: %v", err)
			}
			for _, name := range []string{db, filepath.Join(ws.Root, "seed.json")} {
				if _, err := os.Stat(name); err != nil {
					t.Errorf("lost %s: %v", filepath.Base(name), err)
				}
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			if err := replace(); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(db); !os.IsNotExist(err) {
				t.Fatalf("database after close: %v", err)
			}
		})
	}
}
