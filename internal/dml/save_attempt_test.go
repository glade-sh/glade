package dml

import (
	"errors"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSaveAttemptNested(t *testing.T) {
	for _, keepInner := range []bool{false, true} {
		org := testOrg()
		e := NewEngine(&org)
		j := storage.NewIsolationJournal(&org)
		e.IsolationJournal = j
		savepoint := j.Mark()
		original := len(org.Objects["Account"].Records)
		insert := func(name string) storage.ID {
			row := e.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}}})[0]
			if !row.Success {
				t.Fatal(row.Error)
			}
			return row.ID
		}
		discard := func(a *SaveAttempt) {
			if err := a.TakeBack(); err != nil {
				t.Fatal(err)
			}
		}
		before := insert("before")
		outer := BeginSaveAttempt(nil, SaveScope{Journal: j})
		first := insert("first")
		released := 0
		inner := BeginSaveAttempt(outer, SaveScope{Journal: j, Release: func() { released++ }})
		stale := *inner
		second := insert("second")
		if outer.Current(j) != inner || !inner.HasRecordChanges() {
			t.Fatal("missing inner write")
		}
		if keepInner {
			inner.Keep()
			discard(outer)
		} else {
			discard(inner)
			outer.Keep()
		}
		later := insert("later")
		discard(inner)
		discard(&stale)
		outer.Keep()
		records := org.Objects["Account"].Records
		if _, ok := records[first]; ok == keepInner {
			t.Fatal("wrong outer row")
		}
		if _, ok := records[second]; ok {
			t.Fatal("inner row survived")
		}
		if records[before].ID != before || records[later].ID != later || released != 1 {
			t.Fatal("closed twice or lost separate work")
		}
		if err := j.Rollback(savepoint); err != nil || len(org.Objects["Account"].Records) != original {
			t.Fatalf("savepoint rollback: %v", err)
		}
	}
}

func TestSaveAttemptSnapshotOnException(t *testing.T) {
	org := testOrg()
	e := NewEngine(&org)
	restored := false
	func() {
		defer func() {
			if recover() != "stop" {
				t.Fatal("lost exception")
			}
		}()
		a := BeginSaveAttempt(nil, SaveScope{
			RestoreOrg:     e.snapshotOrgForRollback(),
			RestoreEffects: func() { _, restored = org.Objects["Account"] },
		})
		defer func() {
			if err := a.TakeBack(); err != nil {
				t.Fatal(err)
			}
		}()
		delete(org.Objects, "Account")
		panic("stop")
	}()
	if !restored {
		t.Fatal("effects read a discarded store")
	}
}

func TestSaveAttemptIndependentJournal(t *testing.T) {
	org := testOrg()
	j := storage.NewIsolationJournal(&org)
	outer := BeginSaveAttempt(nil, SaveScope{Journal: j})
	sub, finish := j.BeginIndependent()
	inner := BeginSaveAttempt(outer, SaveScope{Journal: sub})
	if inner.parent != nil || outer.Current(j) != outer {
		t.Fatal("subscriber joined publisher")
	}
	inner.Keep()
	finish()
	outer.Keep()
}

func TestSaveAttemptKeepsFirstEngineState(t *testing.T) {
	org := testOrg()
	e := NewEngine(&org)
	e.IsolationJournal = storage.NewIsolationJournal(&org)
	e.duplicates.batch = map[storage.ID]bool{"earlier": true}
	e.pendingCreatedAutomation = map[storage.ID]bool{"earlier": true}
	e.summaryUpdates = map[string]SummaryUpdate{"p": {Object: "original"}}
	outer := BeginSaveAttempt(nil, SaveScope{Journal: e.IsolationJournal})
	e.SetSaveAttempt(outer)
	for i := 0; i < 2; i++ {
		child := BeginSaveAttempt(outer, SaveScope{Journal: e.IsolationJournal})
		e.touchSaveAttempt()
		e.duplicates.batch["earlier"] = false
		e.pendingCreatedAutomation["earlier"] = false
		e.summaryUpdates["p"] = SummaryUpdate{Object: "changed"}
		e.IDs.Sequences["Account"] = uint64(10 + i)
		child.Keep()
	}
	if err := outer.TakeBack(); err != nil {
		t.Fatal(err)
	}
	if !e.duplicates.batch["earlier"] || !e.pendingCreatedAutomation["earlier"] || e.summaryUpdates["p"].Object != "original" || e.IDs.Sequences["Account"] >= 10 {
		t.Fatal("kept child overwrote the outer before-image")
	}
}

func TestSaveAttemptDirectObserver(t *testing.T) {
	org := testOrg()
	e := NewEngine(&org)
	errDiscard := errors.New("discard")
	var seen []storage.ID
	e.ChangeObserver = func(_ string, _, after storage.Record) { seen = append(seen, after.ID) }
	insert := func(engine *Engine) error {
		row := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("child")}}})[0]
		if !row.Success {
			t.Fatal(row.Error)
		}
		return nil
	}
	err := e.WithTransaction(func(engine *Engine) error {
		if err := engine.WithTransaction(insert); err != nil {
			t.Fatal(err)
		}
		if len(seen) != 0 {
			t.Fatal("published before outer acceptance")
		}
		return errDiscard
	})
	if err != errDiscard || len(seen) != 0 {
		t.Fatalf("discarded notifications %v, err=%v", seen, err)
	}
	if err := e.WithTransaction(insert); err != nil || len(seen) != 1 {
		t.Fatalf("kept notifications %v, err=%v", seen, err)
	}
}
