package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE flow_after_save_self_update_triggers/org.tsv (trig_bulk): the three
// interviews of one save write through one update. A second write of the same
// records is a second update, and each object has its own.
func TestCollectFlowSourceUpdatesBatchesInterviewWrites(t *testing.T) {
	e := &Engine{}
	finish := e.CollectFlowSourceUpdates()
	inner := e.CollectFlowSourceUpdates()
	*e.flowSourceUpdates = append(*e.flowSourceUpdates, FlowSourceUpdate{Object: "Case", ID: "500000000000001AAA"})
	if got := inner(); len(got) != 1 || len(got[0]) != 1 {
		t.Fatalf("inner batches = %v", got)
	}
	for _, id := range []storage.ID{"001000000000001AAA", "001000000000002AAA", "001000000000003AAA"} {
		*e.flowSourceUpdates = append(*e.flowSourceUpdates,
			FlowSourceUpdate{Object: "Account", ID: id},
			FlowSourceUpdate{Object: "Account", ID: id[:15]})
	}
	mark := e.flowSourceUpdateMark()
	*e.flowSourceUpdates = append(*e.flowSourceUpdates, FlowSourceUpdate{Object: "Contact", ID: "003000000000001AAA"})
	e.dropFlowSourceUpdates(mark)
	*e.flowSourceUpdates = append(*e.flowSourceUpdates, FlowSourceUpdate{Object: "Contact", ID: "003000000000002AAA"})
	batches := finish()
	if e.flowSourceUpdates != nil {
		t.Fatal("collection still open")
	}
	var got []string
	for _, batch := range batches {
		line := batch[0].Object
		for _, update := range batch {
			line += " " + string(update.ID[12:15])
		}
		got = append(got, line)
	}
	want := []string{"Account 001 002 003", "Account 001 002 003", "Contact 002"}
	if len(got) != len(want) {
		t.Fatalf("batches = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("batches = %q, want %q", got, want)
		}
	}
}

// Round 4: the Flow's prior image is found by Id identity, so a criteria
// check by a 15-character Id sees the 18-character prior and the reverse.
func TestFlowPriorRecordMatchesIDWidths(t *testing.T) {
	const long storage.ID = "001000000000042AAA"
	short := storage.IDIdentityKey(long)
	for _, tc := range []struct{ stored, asked storage.ID }{{long, short}, {short, long}} {
		e := &Engine{PriorRecords: map[storage.ID]storage.Record{tc.stored: {ID: tc.stored, Object: "Account"}}}
		if e.flowPriorRecord(tc.asked) == nil {
			t.Fatalf("prior stored under %s not found by %s", tc.stored, tc.asked)
		}
	}
}
