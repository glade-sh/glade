package storage

import (
	"slices"
	"testing"
)

func TestRecordMapReads(t *testing.T) {
	missing := ObjectState{}
	table := NewObjectState(ObjectDefinition{APIName: "Account"})
	if missing.CloneRecords() != nil || table.CloneRecords() == nil {
		t.Fatal("a copy must keep a missing map apart from an empty one")
	}
	if missing.RecordsDeepEqual(table) || !missing.RecordsDeepEqual(ObjectState{}) {
		t.Fatal("a missing map must differ from an empty one only")
	}
	const first, second ID = "001000000000001", "001000000000002"
	table.PutRecord(second, Record{ID: second})
	table.PutRecord(first, Record{ID: first})
	if got := slices.Sorted(table.RecordIDs()); !slices.Equal(got, []ID{first, second}) {
		t.Fatalf("ids = %v", got)
	}
	version := table.RecordsVersion()
	rows := table.CloneRecords()
	copied := ObjectState{}
	copied.SetRecords(rows)
	if !copied.RecordsDeepEqual(table) {
		t.Fatal("the copy differs from its table")
	}
	delete(rows, first)
	if len(table.Records) != 2 || table.RecordsVersion() != version {
		t.Fatal("a write to the copy reached the table")
	}
	copied.DeleteRecord(first)
	if copied.RecordsDeepEqual(table) {
		t.Fatal("tables with different rows are equal")
	}
}
