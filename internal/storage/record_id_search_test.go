package storage

import (
	"fmt"
	"testing"
)

// An ID finds its record in the 15 and the 18 character form, whichever of them
// the table uses as its key.
func TestLookupRecordByIDReadsBothForms(t *testing.T) {
	records := make(map[ID]Record)
	for i := range 40 {
		id := ID(fmt.Sprintf("a010000000000%02d", i))
		if i%2 == 0 {
			id = ID(ID18(string(id)))
		}
		records[id] = Record{ID: id, Fields: map[string]Value{"Number": IntegerValue(int64(i))}}
	}
	for i := range 40 {
		short := fmt.Sprintf("a010000000000%02d", i)
		for _, id := range []ID{ID(short), ID(ID18(short))} {
			stored, record, ok := LookupRecordByID(records, id)
			if !ok || record.ID != stored || record.Fields["Number"].Integer != int64(i) || !IDsEqual(stored, id) {
				t.Fatalf("%s found %q, %v, %v", id, stored, record.Fields["Number"].Integer, ok)
			}
		}
	}
	before := RecordIdentityScanCount()
	for _, id := range []ID{"a01000000000099", "A01000000000001", "a01", ""} {
		if stored, _, ok := LookupRecordByID(records, id); ok {
			t.Fatalf("%q found %q", id, stored)
		}
	}
	if scans := RecordIdentityScanCount() - before; scans != 3 {
		t.Fatalf("%d searches read the table, want 3", scans)
	}
}

func BenchmarkLookupRecordByIDMiss(b *testing.B) {
	records := make(map[ID]Record)
	for i := range 1000 {
		id := ID(fmt.Sprintf("a01000000000%03d", i))
		records[id] = Record{ID: id}
	}
	for b.Loop() {
		if _, _, ok := LookupRecordByID(records, "a02000000000001"); ok {
			b.Fatal("found a record that the table lacks")
		}
	}
}
