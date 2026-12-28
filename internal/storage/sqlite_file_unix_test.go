//go:build unix

package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSQLiteReadersNeedOnlyDatabaseAccess(t *testing.T) {
	db := filepath.Join(t.TempDir(), "shared.sqlite")
	owner, err := OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if err := os.Chmod(db, 0640); err != nil {
		t.Fatal(err)
	}
	// Model a group reader who has no access to the owner's private file.
	private := db + ".glade-open"
	if err := os.WriteFile(private, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(private, 0); err != nil {
		t.Fatal(err)
	}
	dsn := "file:" + db + "?mode=ro"
	if _, err := LoadSQLite(dsn); err != nil {
		t.Errorf("load: %v", err)
	}
	second, _, err := OpenSQLiteUnchanged(dsn)
	if err != nil {
		t.Errorf("open unchanged: %v", err)
	} else if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenSQLite(dsn)
	if err != nil {
		t.Errorf("open: %v", err)
	} else if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(private, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(private); err != nil || string(got) != "private" {
		t.Fatalf("changed sibling file: %q, %v", got, err)
	}
}

func TestSQLiteResetThroughLink(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, "saved.sqlite")
	alias := filepath.Join(root, "view.sqlite")
	store, err := OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := os.Symlink(db, alias); err != nil {
		t.Fatal(err)
	}
	cleared := false
	clear := func(locked os.FileInfo) error {
		target, err := os.Stat(db)
		if err != nil || !os.SameFile(target, locked) {
			t.Fatalf("reset did not lock the link target: %v", err)
		}
		cleared = true
		return nil
	}
	if err := RemoveClosedSQLite(alias, clear); !errors.Is(err, errSQLiteInUse) || cleared {
		t.Fatalf("reset via symlink: %v, cleared=%t", err, cleared)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if err := RemoveClosedSQLite(alias, clear); err != nil || !cleared {
		t.Fatalf("reset after close: %v, cleared=%t", err, cleared)
	}
	if _, err := os.Lstat(alias); !os.IsNotExist(err) {
		t.Fatalf("link after reset: %v", err)
	}
	if _, err := os.Stat(db); err != nil {
		t.Fatal(err)
	}
}

func TestSQLiteResetHoldsFileDuringCleanup(t *testing.T) {
	db := filepath.Join(t.TempDir(), "saved.sqlite")
	store, err := OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	err = RemoveClosedSQLite(db, func(os.FileInfo) error {
		if other, err := OpenSQLite(db); !errors.Is(err, errSQLiteInUse) {
			if other != nil {
				other.Close()
			}
			t.Fatalf("opened database during reset: %v", err)
		}
		if err := os.Rename(db, db+".old"); err != nil {
			return err
		}
		return os.WriteFile(db, []byte("replacement"), 0600)
	})
	if err == nil {
		t.Fatal("reset accepted a changed file")
	}
	if data, err := os.ReadFile(db); err != nil || string(data) != "replacement" {
		t.Fatalf("changed replacement: %v, %q", err, data)
	}
}
