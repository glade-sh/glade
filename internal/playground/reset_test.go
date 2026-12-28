package playground

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScratchDatabaseSpelling(t *testing.T) {
	root := t.TempDir()
	data, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	dir := filepath.Join("cache", "data")
	if err := data.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "Org.sqlite")
	if err := data.WriteFile(name, []byte("saved"), 0600); err != nil {
		t.Fatal(err)
	}
	entry, err := data.Lstat(name)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := data.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(root, dir, "org.sqlite")
	e := scratchEntry{data, name, entry}
	matches := func() bool {
		t.Helper()
		siblings, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		return e.isDatabase(db, entry, parent, parent, siblings)
	}
	// Model a lookup on a case-insensitive disk even on a case-sensitive host.
	if !matches() {
		t.Error("missed the database listed with a different case")
	}
	if _, err := os.Lstat(db); os.IsNotExist(err) {
		// Here both spellings can exist. Preserve the exact one on failure.
		if err := data.Link(name, filepath.Join(dir, "org.sqlite")); err != nil {
			t.Fatal(err)
		}
		if matches() {
			t.Error("selected the other hard link instead of the requested entry")
		}
	} else if err != nil {
		t.Fatal(err)
	}
	if err := ClearScratch(data, nil, db); err != nil {
		t.Fatal(err)
	}
	if _, err := data.Stat("cache"); !os.IsNotExist(err) {
		t.Fatalf("cache after reset: %v", err)
	}
}
