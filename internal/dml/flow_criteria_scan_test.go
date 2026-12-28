package dml

import (
	"fmt"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Exercise the criteria scan and stop at the ordered batch sent to Apex.
func flowCriteriaScan(tb testing.TB, size int) func(string) {
	tb.Helper()
	org := testOrg()
	account := org.Objects["Account"]
	var want []storage.ID
	for i := size; i > 0; i-- {
		id := storage.ID(fmt.Sprintf("row%05d", i))
		name := "other"
		if i%2000 == 0 {
			name = "hit"
			want = append(want, id)
		}
		account.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}})
	}
	slices.Reverse(want)
	org.Objects["Account"] = account
	engine := NewEngine(&org)
	frame := newFlowFrame()
	frame.interviewStart = true
	update := storage.FlowRecordUpdate{Name: "Rename", ObjectName: "Account",
		Criteria:         []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", SourceField: "needle"}},
		InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "changed"}},
	}
	var got []storage.ID
	engine.FlowDML = func(op string, rows []storage.Record, _ Options) ([]Result, error) {
		if op != "update" || len(rows) == 0 {
			tb.Fatalf("unexpected %s of %d rows", op, len(rows))
		}
		for _, row := range rows {
			got = append(got, row.ID)
		}
		return nil, nil
	}
	return func(needle string) {
		got = got[:0]
		frame.scalars["needle"] = storage.StringValue(needle)
		count, err := engine.executeFlowRecordUpdate(update, storage.Record{}, storage.ObjectDefinition{}, frame)
		expected := want
		if needle != "hit" {
			expected = nil
		}
		if err != nil || count != len(expected) || !slices.Equal(got, expected) {
			tb.Fatalf("%s: count=%d ids=%v err=%v, want %v", needle, count, got, err, expected)
		}
	}
}

func TestFlowCriteriaScanOrder(t *testing.T) {
	scan := flowCriteriaScan(t, 10000)
	scan("absent")
	scan("hit")
}

func BenchmarkFlowCriteriaScan(b *testing.B) {
	for _, needle := range []string{"absent", "hit"} {
		b.Run(needle, func(b *testing.B) {
			scan := flowCriteriaScan(b, 10000)
			b.ReportAllocs()
			for b.Loop() {
				scan(needle)
			}
		})
	}
}
