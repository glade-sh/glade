package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A checkbox in a filter of Get, Update and Delete Records and of an update of $Record,
// stored or by formula, with a value that is read: checked
// is a record with true, clear one with false and bare one that holds no value, as a
// record that was stored before the field existed.
// NATIVE flow_delete_empty_filter box, boxNe and boxTrue istest 50.0 62.0 67.0 68.0.
func TestFlowCheckboxFilter(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Flag__c": {APIName: "Flag__c", Type: storage.FieldBoolean}, "Text__c": {APIName: "Text__c", Type: storage.FieldString},
		"Formula__c": {APIName: "Formula__c", Type: storage.FieldCalculated, DisplayType: "BOOLEAN", Formula: `Text__c = "x"`},
	}}
	storage.EnsureStandardObject(&org, "User")
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	records := map[string]storage.Record{
		"checked": {Object: "Node__c", Fields: map[string]storage.Value{"Flag__c": storage.BooleanValue(true), "Text__c": storage.StringValue("x")}},
		"clear":   {Object: "Node__c", Fields: map[string]storage.Value{"Flag__c": storage.BooleanValue(false)}},
		"bare":    {Object: "Node__c", Fields: map[string]storage.Value{}},
	}
	for _, c := range []struct {
		operation, value string
		found            []string
	}{
		{"equals", "", nil}, {"notequal", "", []string{"checked"}},
		{"equals", "true", []string{"checked"}}, {"notequal", "true", []string{"clear", "bare"}},
		{"equals", "false", []string{"clear", "bare"}}, {"notequal", "false", []string{"checked"}},
	} {
		value := storage.NullValue()
		if c.value != "" {
			value = storage.BooleanValue(c.value == "true")
		}
		want := map[string]bool{}
		for _, name := range c.found {
			want[name] = true
		}
		for _, field := range []string{"Flag__c", "Formula__c"} {
			item := storage.WorkflowCriteriaItem{Field: field, Operation: c.operation, SourceField: "flag"}
			item.Bind(&value)
			for name, record := range records {
				for element, compare := range map[string]func() (bool, bool){
					"Delete": func() (bool, bool) {
						return engine.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition, storage.ObjectDefinition{}, storage.Record{}, nil)
					},
					"Update": func() (bool, bool) {
						return engine.evaluateFlowRecordUpdateCriterion(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
					},
					"Get": func() (bool, bool) {
						return engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
					},
					"$Record": func() (bool, bool) { return engine.flowRecordFilterHolds(item, record, definition, nil) },
				} {
					if got, known := compare(); !known || got != want[name] {
						t.Errorf("%s, %s %s %q, %s: found %t (known %t), want %t", element, field, c.operation, c.value, name, got, known, want[name])
					}
				}
			}
		}
	}
}
