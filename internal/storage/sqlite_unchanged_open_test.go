package storage

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestOpenSQLiteUnchangedGuardsSaves(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	// A database without tables is a state too.
	store, org, err := OpenSQLiteUnchanged(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if len(org.Objects) != 0 {
		t.Fatalf("new database has %d objects", len(org.Objects))
	}
	org = benchmarkFixtureOrg()
	save := func(store *SQLiteStore) error {
		if err := store.PrepareSave(); err != nil {
			return err
		}
		return store.Save(org)
	}
	for range 2 { // its own saves do not count
		if err := save(store); err != nil {
			t.Fatal(err)
		}
	}
	peer, _, err := OpenSQLiteUnchanged(path)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	if err := save(peer); err != nil {
		t.Fatal(err)
	}
	if err := store.PrepareSave(); !errors.Is(err, ErrSQLiteSnapshotStale) {
		t.Fatalf("PrepareSave after a commit = %v", err)
	}
	if err := store.Save(org); !errors.Is(err, ErrSQLiteSnapshotStale) {
		t.Fatalf("save after a commit = %v", err)
	}
}
