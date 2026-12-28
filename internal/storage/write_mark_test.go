package storage

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestOrgWriteMark(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*OrgState)
		same   bool
	}{
		"nothing":                 {func(*OrgState) {}, true},
		"lazily added object":     {func(org *OrgState) { org.Objects["Case"] = NewObjectState(ObjectDefinition{APIName: "Case"}) }, true},
		"counter":                 {func(org *OrgState) { org.IDSequences["Account"]++ }, false},
		"feature parameter":       {func(org *OrgState) { org.Metadata.FeatureParameters = []FeatureParameterMetadata{{}} }, false},
		"table replaced":          {func(org *OrgState) { org.Objects["Account"] = org.Objects["Account"].Clone() }, false},
		"object without tracking": {func(org *OrgState) { org.Objects["Account"] = ObjectState{Records: map[ID]Record{}} }, false},
		"record": {func(org *OrgState) {
			account := org.Objects["Account"]
			record := sqliteBenchmarkRecord(1)
			account.PutRecord(record.ID, record)
			org.Objects["Account"] = account
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			org := NewOrgState()
			org.Objects["Account"] = NewObjectState(ObjectDefinition{APIName: "Account", KeyPrefix: "001"})
			org.IDSequences = map[string]uint64{"Account": 1}
			mark := org.WriteMark()
			tc.change(&org)
			if got := mark.Unchanged(org); got != tc.same {
				t.Fatalf("Unchanged = %t, want %t", got, tc.same)
			}
		})
	}
}

func TestSQLiteChangedSinceLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.db")
	// A database without tables is a state too.
	store, org, err := OpenSQLiteUnchanged(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	changed := func(want bool) {
		t.Helper()
		if got, _, err := store.ChangedSinceLoad(); err != nil || got != want {
			t.Fatalf("ChangedSinceLoad = %t, %v, want %t", got, err, want)
		}
	}
	changed(false)
	if len(org.Objects) != 0 {
		t.Fatalf("new database has %d objects", len(org.Objects))
	}
	if err := store.PrepareSave(); err != nil {
		t.Fatal(err)
	}
	org = benchmarkFixtureOrg()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	changed(false) // its own save

	peer, saved, err := OpenSQLiteUnchanged(path)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	if err := peer.PrepareSave(); err != nil {
		t.Fatal(err)
	}
	if err := peer.Save(saved); err != nil {
		t.Fatal(err)
	}
	changed(true)
	if err := store.Save(org); !errors.Is(err, ErrSQLiteSnapshotStale) {
		t.Fatalf("save of the older state = %v", err)
	}
	if err := store.PrepareSave(); !errors.Is(err, ErrSQLiteSnapshotStale) {
		t.Fatalf("PrepareSave after a commit = %v", err)
	}
}
