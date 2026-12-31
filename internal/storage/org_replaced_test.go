package storage

import (
	"errors"
	"path/filepath"
	"testing"
)

// A process learns from the database alone that another one replaced the org.
func TestContinuesOrgAcrossProcesses(t *testing.T) {
	seed := func(t *testing.T) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "org.sqlite")
		org := NewOrgState()
		org.OrgID = "00D000000000001"
		org.Objects["Account"] = NewObjectState(ObjectDefinition{APIName: "Account", KeyPrefix: "001"})
		org.IDSequences["Account"] = 3
		store, err := OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for name, tc := range map[string]struct {
		change    func(*OrgState)
		continues bool
	}{
		"save":                    {func(org *OrgState) { org.IDSequences["Account"]++; org.IDSequences["Contact"] = 1 }, true},
		"reset":                   {ResetData, false},
		"reset of the data":       {ResetNonPlatformData, false},
		"reset of the platform":   {ResetPlatformData, false},
		"reset, then many saves":  {func(org *OrgState) { ResetData(org); org.IDSequences["Account"] = 9 }, false},
		"org built anew":          {func(org *OrgState) { before := *org; *org = org.Clone(); org.MarkReplaced(before) }, false},
		"reset by an older Glade": {func(org *OrgState) { org.IDSequences = map[string]uint64{} }, false},
		"another org":             {func(org *OrgState) { org.OrgID = "00D000000000002" }, false},
	} {
		for _, delta := range []bool{false, true} {
			if delta && name == "reset by an older Glade" {
				continue // A delta only raises the counters.
			}
			t.Run(name, func(t *testing.T) {
				path := seed(t)
				store, err := OpenSQLite(path)
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()
				before, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				identity, err := store.OrgIdentity(before)
				if err != nil || identity == 0 {
					t.Fatalf("identity = %d, %v", identity, err)
				}
				after := before.Clone()
				tc.change(&after)
				if delta {
					err = store.SaveDelta(before, after)
				} else {
					err = store.Save(after)
				}
				if err != nil {
					t.Fatal(err)
				}
				loaded, err := LoadSQLite(path)
				if err != nil {
					t.Fatal(err)
				}
				if got := loaded.ContinuesOrg(before); got != tc.continues {
					t.Fatalf("delta %t: continues = %t, want %t", delta, got, tc.continues)
				}
				if tc.continues {
					if again, err := store.OrgIdentity(loaded); err != nil || again != identity {
						t.Fatalf("identity changed from %d to %d, %v", identity, again, err)
					}
				}
			})
		}
	}
}

func TestReloadRefusesANewerDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.sqlite")
	other, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := other.Save(NewOrgState()); err != nil {
		t.Fatal(err)
	}
	store, _, err := OpenSQLiteUnchanged(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := other.db.Exec(`pragma user_version = 99`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Reload(); err == nil {
		t.Fatal("reload accepts a database that a fresh start refuses")
	}
	if changed, _, err := store.ChangedSinceLoad(); err != nil || !changed {
		t.Fatalf("after the refused reload, changed = %t, %v", changed, err)
	}
}

// The rows of a delta can refer to records by ID.
func TestDeltaFromAReplacedOrgIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "org.sqlite")
	org := NewOrgState()
	org.OrgID = "00D000000000001"
	for name, prefix := range map[string]string{"Account": "001", "Contact": "003"} {
		org.Objects[name] = NewObjectState(ObjectDefinition{APIName: name, KeyPrefix: prefix})
	}
	insert := func(org *OrgState, name string, id ID) {
		table := org.Objects[name]
		table.PutRecord(id, Record{ID: id, Object: name, Fields: map[string]Value{}})
		org.Objects[name] = table
	}
	insert(&org, "Account", "001000000000001")
	store, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	before, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	after := before.Clone()
	insert(&after, "Contact", "003000000000001")
	for name, replace := range map[string]func(*OrgState){
		"reset": ResetData, "another org": func(org *OrgState) { org.OrgID = "00D000000000002" },
	} {
		next := before.Clone()
		replace(&next)
		insert(&next, "Account", "001000000000001")
		if err := store.Save(next); err != nil {
			t.Fatal(err)
		}
		if err := store.SaveDelta(before, after); !errors.Is(err, ErrSQLiteSnapshotStale) {
			t.Errorf("%s: delta from the earlier org = %v, want a refusal", name, err)
		}
		if saved, err := store.Load(); err != nil || len(saved.Objects["Contact"].Records) != 0 {
			t.Errorf("%s: the refused Contact is saved, %v", name, err)
		}
	}
	if err := store.Save(before); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDelta(before, after); err != nil {
		t.Errorf("delta on the same org: %v", err)
	}
}
