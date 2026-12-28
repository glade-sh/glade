package dml

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// summaryCascadeRows has lines that can have details of their own. Every
// step-th line has one with a lock on it, which refuses the delete of the line.
func summaryCascadeRows(tb testing.TB, n, step int) (*Engine, storage.ID, []storage.Record) {
	tb.Helper()
	org := summaryBatchOrg(true)
	reference := func(name, prefix, field, parent string, relation storage.Relationship) {
		relation.Field, relation.ParentObjects = field, []string{parent}
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: name, KeyPrefix: prefix, Relations: []storage.Relationship{relation},
			Fields: map[string]storage.Field{field: {APIName: field, Type: storage.FieldReference, ReferenceTo: []string{parent}}},
		}, Records: map[storage.ID]storage.Record{}}
	}
	reference("Part__c", "a02", "Line__c", "Line__c", storage.Relationship{CascadeDelete: true})
	reference("Lock__c", "a03", "Part__c", "Part__c", storage.Relationship{RestrictedDelete: true})
	storage.TrackOrgRecords(&org)
	e := NewEngine(&org)
	insert := func(rows ...storage.Record) []storage.ID {
		saved := e.Insert(rows)
		checkSummarySaves(tb, saved)
		ids := make([]storage.ID, len(saved))
		for i := range saved {
			ids[i] = saved[i].ID
		}
		return ids
	}
	parent := insert(storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("p")}})[0]
	lines := make([]storage.Record, n)
	for i := range lines {
		lines[i] = storage.Record{Object: "Line__c", Fields: map[string]storage.Value{"Account__c": storage.IDValue(parent), "Amount__c": storage.DecimalValue("1.25")}}
	}
	for i, id := range insert(lines...) {
		lines[i].ID = id
		if step != 0 && i%step == step-1 {
			part := insert(storage.Record{Object: "Part__c", Fields: map[string]storage.Value{"Line__c": storage.IDValue(id)}})[0]
			insert(storage.Record{Object: "Lock__c", Fields: map[string]storage.Value{"Part__c": storage.IDValue(part)}})
		}
	}
	e.TakeSummaryUpdates()
	return &e, parent, lines
}

func TestStagedTotalsFollowTheRowsCheckpoint(t *testing.T) {
	for _, step := range []int{0, 2, 3, 6} {
		t.Run(fmt.Sprint(step), func(t *testing.T) {
			e, id, rows := summaryCascadeRows(t, 6, step)
			kept := 0
			for i, result := range e.Delete(rows) {
				if refused := step != 0 && i%step == step-1; result.Success == refused {
					t.Fatalf("row %d: %+v", i, result)
				} else if refused {
					kept++
				}
			}
			want := storage.DecimalValue(fmt.Sprintf("%d.%02d", 125*kept/100, 125*kept%100))
			if got := e.Org.Objects["Account"].Records[id].Fields["Total__c"]; !summaryValuesEqual(got, want) {
				t.Errorf("stored %q, want %q", got.Decimal, want.Decimal)
			}
			updates := e.TakeSummaryUpdates()
			if len(updates) != 1 || !summaryValuesEqual(updates[0].After.Fields["Total__c"], want) || len(updates[0].causes) != len(rows)-kept {
				t.Errorf("queued %+v, want %q", updates, want.Decimal)
			}
		})
	}
}

// Each row has a rollback point of its own. The parent is still written once.
func TestStagedTotalsWriteOnceUnderCheckpoints(t *testing.T) {
	e, _, rows := summaryCascadeRows(t, 200, 0)
	version := e.Org.Objects["Account"].RecordsVersion()
	checkSummarySaves(t, e.Delete(rows))
	if writes := e.Org.Objects["Account"].RecordsVersion() - version; writes != 1 {
		t.Errorf("%d parent writes, want 1", writes)
	}
}

func BenchmarkSummaryCascadeDelete(b *testing.B) {
	for _, step := range []int{0, 20} {
		b.Run(fmt.Sprintf("2000/refused=%t", step != 0), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				e, _, rows := summaryCascadeRows(b, 2000, step)
				b.StartTimer()
				e.Delete(rows)
			}
		})
	}
}
