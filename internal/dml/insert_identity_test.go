package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestInsertDuplicateIDSpellings(t *testing.T) {
	for _, tracked := range []bool{false, true} {
		org := testOrg()
		table := org.Objects["Account"]
		if tracked {
			table.TrackRecords()
		}
		g := storage.NewRuntimeIDGeneratorForOrg(&org)
		for i := range 10_000 {
			id, err := g.Next("Account")
			if err != nil {
				t.Fatal(err)
			}
			if i%2 == 0 {
				id = storage.ID(storage.ID18(string(id)))
			}
			row := storage.Record{Object: "Account", ID: id}
			row.System.IsDeleted = i%2 == 0
			table.PutRecord(id, row)
		}
		org.Objects["Account"] = table
		org.IDSequences["Account"] = 9_998
		e := NewEngine(&org)
		record := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("New")}}
		before := storage.RecordIdentityScanCount()
		result := e.Insert([]storage.Record{record, record, record})
		scans := storage.RecordIdentityScanCount() - before
		if scans != 0 {
			t.Fatalf("tracked %t: %d identity scans over 10000 rows", tracked, scans)
		}
		next, err := g.Next("Account")
		if err != nil || len(result) != 3 || result[0].Success || result[0].StatusCode != "DUPLICATE_VALUE" ||
			result[1].Success || result[1].StatusCode != "DUPLICATE_VALUE" || !result[2].Success || result[2].ID != next ||
			org.IDSequences["Account"] != 10_001 || len(org.Objects["Account"].Records) != 10_001 {
			t.Fatalf("tracked %t: expected two duplicate errors then slot 10001, counter %d, rows %d", tracked, org.IDSequences["Account"], len(org.Objects["Account"].Records))
		}
	}
}

func TestDuplicateIDLookupDoesNotAllocate(t *testing.T) {
	table := testOrg().Objects["Account"]
	short := storage.ID("00110000000000Z")
	long := storage.ID(storage.ID18(string(short)))
	table.PutRecord(short, storage.Record{Object: "Account", ID: short})
	if !table.HasRecordID(long) {
		t.Fatal("long ID missed short key")
	}
	table.DeleteRecord(short)
	table.PutRecord(long, storage.Record{Object: "Account", ID: long})
	if n := testing.AllocsPerRun(100, func() {
		if !table.HasRecordID(short) || table.HasRecordID("00110000000000Y") {
			t.Fatal("wrong duplicate lookup")
		}
	}); n != 0 {
		t.Fatalf("duplicate checks allocated %g times", n)
	}
}
