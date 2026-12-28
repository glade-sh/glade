package storage

import "testing"

func TestIsolationJournalRollbackRebuildsIndexes(t *testing.T) {
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{
			APIName: "Account",
			Indexes: []IndexDefinition{{
				Name:   "Account.Id",
				Object: "Account",
				Fields: []string{"Id"},
			}},
		},
		Records: map[ID]Record{},
	}
	RebuildIndexes(&org)

	journal := NewIsolationJournal(&org)
	mark := journal.Mark()
	id := ID("001000000000001")
	journal.RecordInsert("Account", id)
	account := org.Objects["Account"]
	account.Records[id] = Record{ID: id, Object: "Account"}
	org.Objects["Account"] = account
	RebuildObjectIndexes(&org, "Account")

	if ids, ok := LookupIndex(org.Objects["Account"], "Id", IDValue(id)); !ok || len(ids) != 1 {
		t.Fatalf("pre-rollback index = %#v, %v; want inserted id", ids, ok)
	}
	if err := journal.Rollback(mark); err != nil {
		t.Fatalf("rollback failed: %v", err)
	}
	if _, exists := org.Objects["Account"].Records[id]; exists {
		t.Fatalf("inserted record survived rollback")
	}
	if ids, ok := LookupIndex(org.Objects["Account"], "Id", IDValue(id)); !ok || len(ids) != 0 {
		t.Fatalf("post-rollback index = %#v, %v; want empty index hit", ids, ok)
	}
}

func TestIsolationJournalNestedMarksRestoreRecordsAndSequences(t *testing.T) {
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{Definition: ObjectDefinition{APIName: "Account"}, Records: map[ID]Record{}}
	org.IDSequences["Account"] = 10
	journal := NewIsolationJournal(&org)
	outer := journal.Mark()
	id := ID("001000000000001")
	journal.RecordSequence("Account")
	org.IDSequences["Account"] = 11
	journal.RecordInsert("Account", id)
	org.Objects["Account"].Records[id] = Record{ID: id, Object: "Account", Fields: map[string]Value{"Name": StringValue("original")}}
	update := func(name string) {
		before := org.Objects["Account"].Records[id]
		journal.RecordUpdate("Account", id, before)
		after := before.Clone()
		after.Fields["Name"] = StringValue(name)
		org.Objects["Account"].Records[id] = after
	}
	check := func(name string, sequence uint64) {
		t.Helper()
		got := org.Objects["Account"].Records[id]
		if got.Fields["Name"].String != name || org.IDSequences["Account"] != sequence {
			t.Fatalf("rollback state = %#v / %d; want %s / %d", got.Fields, org.IDSequences["Account"], name, sequence)
		}
	}
	inner := journal.Mark()
	update("first")
	update("second")
	journal.RecordSequence("Account")
	org.IDSequences["Account"] = 12
	nested := journal.Mark()
	update("third")
	journal.RecordSequence("Account")
	org.IDSequences["Account"] = 13
	if err := journal.Rollback(nested); err != nil {
		t.Fatal(err)
	}
	check("second", 12)
	update("fourth")
	if err := journal.Rollback(inner); err != nil {
		t.Fatal(err)
	}
	check("original", 11)
	if err := journal.Rollback(outer); err != nil {
		t.Fatal(err)
	}
	if _, exists := org.Objects["Account"].Records[id]; exists {
		t.Fatal("outer rollback resurrected inserted record")
	}
	if org.IDSequences["Account"] != 10 {
		t.Fatalf("outer sequence = %d", org.IDSequences["Account"])
	}
}

func TestIsolationJournalRepeatedUpdatesAcrossMarks(t *testing.T) {
	org := NewOrgState()
	id := ID("001000000000001")
	org.Objects["Account"] = ObjectState{Definition: ObjectDefinition{APIName: "Account"}, Records: map[ID]Record{id: {ID: id, Object: "Account", Fields: map[string]Value{"Name": StringValue("original")}}}}
	journal := NewIsolationJournal(&org)
	outer := journal.Mark()
	update := func(name string) {
		before := org.Objects["Account"].Records[id]
		journal.RecordUpdate("Account", id, before)
		after := before.Clone()
		after.Fields["Name"] = StringValue(name)
		org.Objects["Account"].Records[id] = after
	}
	update("first")
	inner := journal.Mark()
	update("second")
	if err := journal.Rollback(inner); err != nil {
		t.Fatal(err)
	}
	if got := org.Objects["Account"].Records[id].Fields["Name"].String; got != "first" {
		t.Fatalf("inner rollback = %q", got)
	}
	if err := journal.Rollback(outer); err != nil {
		t.Fatal(err)
	}
	if got := org.Objects["Account"].Records[id].Fields["Name"].String; got != "original" {
		t.Fatalf("outer rollback = %q", got)
	}
}

// A rollback to an older mark leaves nothing for a newer one to undo.
func TestIsolationJournalRollbackPastNewerMark(t *testing.T) {
	org := NewOrgState()
	org.Objects["Account"] = ObjectState{Definition: ObjectDefinition{APIName: "Account"}, Records: map[ID]Record{}}
	journal := NewIsolationJournal(&org)
	outer := journal.Mark()
	insert := func(id ID) {
		journal.RecordSequence("Account")
		journal.RecordInsert("Account", id)
		org.Objects["Account"].Records[id] = Record{ID: id, Object: "Account"}
	}
	insert("001000000000001")
	insert("001000000000002")
	newer := journal.Mark()
	insert("001000000000003")
	if err := journal.Rollback(outer); err != nil {
		t.Fatal(err)
	}
	insert("001000000000004")
	if err := journal.Rollback(newer); err != nil {
		t.Fatal(err)
	}
	if _, kept := org.Objects["Account"].Records["001000000000004"]; !kept || len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("records = %v", org.Objects["Account"].Records)
	}
	journal.DiscardSince(newer)
	if err := journal.Rollback(outer); err != nil || len(org.Objects["Account"].Records) != 0 {
		t.Fatalf("records = %v, error %v", org.Objects["Account"].Records, err)
	}
}

func TestSubscriberRollbackKeepsValueAndNullTogether(t *testing.T) {
	org := NewOrgState()
	EnsureStandardObject(&org, "Account")
	id := ID("001000000000001")
	base := Record{ID: id, Object: "Account", Fields: map[string]Value{
		"Name": StringValue("original"), "Phone": StringValue("old"),
	}, ExplicitNulls: map[string]bool{"Description": true, "Website": true}}
	published := Record{ID: id, Object: "Account", Fields: map[string]Value{
		"Name": StringValue("published"), "Phone": StringValue("published"),
		"Description": StringValue("published"), "Website": StringValue("published"),
	}}
	retained := published.Clone()
	retained.Fields["Description"] = StringValue("subscriber")
	delete(retained.Fields, "Phone")
	retained.ExplicitNulls = map[string]bool{"Phone": true}

	saved := org.CloneCopyOnWrite()
	EnsureMutableObjectRecords(&saved, base.Object)
	table := saved.Objects[base.Object]
	table.PutRecord(id, base)
	saved.Objects[base.Object] = table
	parent := NewIsolationJournal(&org)
	mark := parent.Mark()
	parent.RecordUpdate(base.Object, id, base)
	child, finish := parent.BeginIndependent()
	child.RecordUpdate(base.Object, id, published)
	table = org.Objects[base.Object]
	table.PutRecord(id, retained)
	org.Objects[base.Object] = table
	next := saved.CloneCopyOnWrite()
	child.ApplyIndependent(&next)
	if !sqliteRecordEqual(saved.Objects[base.Object].Records[id], base) {
		t.Error("staging the subscriber changed the saved record")
	}
	finish()
	if err := parent.Rollback(mark); err != nil {
		t.Fatal(err)
	}
	got := org.Objects[base.Object].Records[id]
	if !sqliteRecordEqual(next.Objects[base.Object].Records[id], got) {
		t.Error("independent save differs from publisher rollback")
	}
	if got.Fields["Description"].String != "subscriber" || got.ExplicitNulls["Description"] {
		t.Error("subscriber value hidden by original null")
	}
	if _, exists := got.Fields["Phone"]; exists || !got.ExplicitNulls["Phone"] {
		t.Error("subscriber null lost")
	}
	if _, exists := got.Fields["Website"]; exists || !got.ExplicitNulls["Website"] || got.Fields["Name"].String != "original" {
		t.Error("publisher-only changes survived")
	}
}
