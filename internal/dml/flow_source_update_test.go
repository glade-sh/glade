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
