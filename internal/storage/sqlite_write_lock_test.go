//go:build darwin || linux

package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/sys/unix"
)

func TestSQLiteGuardAllowsWriterLocks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.sqlite")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.db.Exec("create table example(n); insert into example values(1)"); err != nil {
		t.Fatal(err)
	}
	// Linux has separate flock and record lock tables. Check that even
	// there the store does not keep a whole-file flock between writes.
	if runtime.GOOS == "linux" {
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
			t.Errorf("idle store holds a whole-file flock: %v", err)
		}
	}
}
