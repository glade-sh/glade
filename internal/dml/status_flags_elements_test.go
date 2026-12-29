package dml

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Get, Update and Delete Records themselves, on records that the engine stored: the
// stored flags are stale.
func TestStatusFlagElements(t *testing.T) {
	for _, c := range []struct {
		object, field, statusField, open, closed, written string
		extra                                             map[string]storage.Value
	}{
		{"Case", "IsClosed", "Status", "New", "Closed", "Subject", nil},
		{"Task", "IsClosed", "Status", "Not Started", "Completed", "Subject", nil},
		{"Opportunity", "IsClosed", "StageName", "Prospecting", "Closed Lost", "Name", map[string]storage.Value{"Name": storage.StringValue("deal"), "CloseDate": storage.DateValue("2026-01-01")}},
		{"Opportunity", "IsWon", "StageName", "Prospecting", "Closed Won", "Name", map[string]storage.Value{"Name": storage.StringValue("deal"), "CloseDate": storage.DateValue("2026-01-01")}},
	} {
		t.Run(c.object+"."+c.field, func(t *testing.T) {
			engine, org := statusFlagEngine(t)
			names := map[storage.ID]string{}
			// add stores a record as the engine does, then changes what is stored.
			add := func(name, status string, change func(map[string]storage.Value)) {
				fields := map[string]storage.Value{c.statusField: storage.StringValue(status)}
				maps.Copy(fields, c.extra)
				record := insertStatusRecord(t, engine, org, c.object, fields).Clone()
				if change != nil {
					change(record.Fields)
					state := org.Objects[c.object]
					state.PutRecord(record.ID, record)
					org.Objects[c.object] = state
				}
				names[record.ID] = name
			}
			add("open", c.open, nil)
			add("closed", c.closed, nil)
			add("old", c.closed, func(fields map[string]storage.Value) { delete(fields, c.field) })
			add("unknown", c.open, func(fields map[string]storage.Value) { fields[c.statusField] = storage.StringValue("Parked") })
			noDefinition := storage.ObjectDefinition{}
			var written []storage.ID
			engine.FlowDML = func(_ string, rows []storage.Record, _ Options) ([]Result, error) {
				results := make([]Result, len(rows))
				for i, row := range rows {
					written = append(written, row.ID)
					results[i] = Result{ID: row.ID, Success: true}
				}
				return results, nil
			}
			found := func(ids []storage.ID) string {
				var out []string
				for _, id := range ids {
					out = append(out, names[id])
				}
				slices.Sort(out)
				return strings.Join(out, " ")
			}
			get := func(criteria []storage.WorkflowCriteriaItem) []storage.Record {
				rows, _, err := engine.flowRecordLookupRecords(storage.FlowRecordLookup{Name: "Find", ObjectName: c.object, Criteria: criteria}, storage.Record{}, noDefinition, newFlowFrame())
				if err != nil {
					t.Fatalf("Get: %v", err)
				}
				return rows
			}
			// A record with a status that Glade knows nothing about answers as in
			// 0.5.4: its stored false is not "False", nor is it "True".
			for _, q := range []struct{ operation, value, want string }{
				{"equals", "False", "open"},
				{"notEqual", "True", "open unknown"},
				{"equals", "True", "closed old"},
			} {
				criteria := func() []storage.WorkflowCriteriaItem {
					return []storage.WorkflowCriteriaItem{{Field: c.field, Operation: q.operation, Value: q.value}}
				}
				var ids []storage.ID
				for _, row := range get(criteria()) {
					ids = append(ids, row.ID)
					for name := range row.Fields {
						if strings.Contains(name, "\x00") {
							t.Errorf("Get returns a mark: %q", name)
						}
					}
				}
				if got := found(ids); got != q.want {
					t.Errorf("Get %s %s %s: found %q, want %q", c.field, q.operation, q.value, got, q.want)
				}
				written = nil
				update := storage.FlowRecordUpdate{Name: "Touch", ObjectName: c.object, Criteria: criteria(), InputAssignments: []storage.WorkflowFieldUpdate{{Field: c.written, LiteralValue: "touched"}}}
				if _, err := engine.executeFlowRecordUpdate(update, storage.Record{}, noDefinition, newFlowFrame()); err != nil {
					t.Fatalf("Update %s %s: %v", q.operation, q.value, err)
				}
				if got := found(written); got != q.want {
					t.Errorf("Update %s %s %s: found %q, want %q", c.field, q.operation, q.value, got, q.want)
				}
				written = nil
				del := storage.FlowRecordDelete{Name: "Remove", ObjectName: c.object, Criteria: criteria()}
				if _, err := engine.executeFlowRecordDelete(del, storage.Record{}, noDefinition, newFlowFrame()); err != nil {
					t.Fatalf("Delete %s %s: %v", q.operation, q.value, err)
				}
				if got := found(written); got != q.want {
					t.Errorf("Delete %s %s %s: found %q, want %q", c.field, q.operation, q.value, got, q.want)
				}
			}
			// A filter on another field returns what is stored.
			rows := get([]storage.WorkflowCriteriaItem{{Field: c.statusField, Operation: "equals", Value: c.closed}})
			if len(rows) != 2 {
				t.Fatalf("Get by %s found %d records, want 2", c.statusField, len(rows))
			}
			for _, row := range rows {
				_, stored, _ := storage.LookupRecordByID(org.Objects[c.object].Records, row.ID)
				if !maps.EqualFunc(row.Fields, stored.Fields, storage.ValuesEqual) {
					t.Errorf("Get by %s returns %v of %q, stored %v", c.statusField, row.Fields, names[row.ID], stored.Fields)
				}
			}
		})
	}
}
