package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE flow-filter-operators/letters-ijk J, istest 62.0. A null
// collection and an entry with a null value are different predicates.
func TestFlowQueryCollectionMembership(t *testing.T) {
	e, org := statusFlagEngine(t)
	def := org.Objects["Case"].Definition
	text := storage.StringValue
	for _, c := range []struct {
		name        string
		list        []storage.Value
		in, outside string
	}{
		{"never assigned", nil, "", "abc"},
		{"filled", []storage.Value{text("ABC")}, "a", "bc"},
		{"empty entry", []storage.Value{storage.NullValue()}, "", "ab"},
		{"both", []storage.Value{text("abc"), text("")}, "a", "b"},
	} {
		frame := newFlowFrame()
		frame.variables["choices"] = storage.FlowVariable{Name: "choices", DataType: "String", IsCollection: true}
		if c.list != nil {
			frame.scalars["choices"] = storage.Value{Kind: storage.ValueList, List: c.list}
		}
		for op, want := range map[string]string{"in": c.in, "notin": c.outside} {
			for _, element := range []string{"Get", "Update", "Delete"} {
				item := storage.WorkflowCriteriaItem{Field: "Subject", Operation: op, SourceField: "choices"}
				var got string
				for i, v := range []storage.Value{text("abc"), text("def"), storage.NullValue()} {
					row := storage.Record{Object: "Case", Fields: map[string]storage.Value{"Subject": v}}
					var match, ok bool
					switch element {
					case "Get":
						match, ok = e.evaluateFlowLookupCriteria(item, row, def, storage.Record{}, storage.ObjectDefinition{}, frame)
					case "Update":
						match, ok = e.evaluateFlowRecordUpdateCriterion(item, row, def, storage.Record{}, storage.ObjectDefinition{}, frame)
					case "Delete":
						match, ok = e.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Criteria: []storage.WorkflowCriteriaItem{item}}, row, def, storage.ObjectDefinition{}, storage.Record{}, frame)
					}
					if !ok {
						got += "?"
					} else if match {
						got += "abc"[i : i+1]
					}
				}
				if got != want {
					t.Errorf("%s %s %s got %q, want %q", element, c.name, op, got, want)
				}
			}
		}
	}
}
