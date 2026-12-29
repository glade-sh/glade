package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A checkbox compared with the fixed value true or false, for Equal To and Not Equal To,
// in each place that asks the shared comparison: Get, Update and Delete Records, and the
// criteria of a workflow rule, which a decision, an assignment rule and a duplicate rule
// share. A checkbox that was never set is not checked. Before, Equal To false found the
// checked records and Not Equal To false the others.
//
// NATIVE flow-filter-operators/more-types/run2 Box_Eq_lit1 and Box_Ne_lit1,
// decision-empty-boolean rec_Eq_false, rec_Eq_true, rec_Ne_false and rec_Ne_true,
// rule_criteria/fields.tsv box_eqFalse and box_neTrue.
func TestCheckboxComparedWithFixedTrueOrFalse(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Flag__c": {APIName: "Flag__c", Type: storage.FieldBoolean},
	}}
	storage.EnsureStandardObject(&org, "User")
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	records := map[string]storage.Record{
		"checked":   {Object: "Node__c", Fields: map[string]storage.Value{"Flag__c": storage.BooleanValue(true)}},
		"unchecked": {Object: "Node__c", Fields: map[string]storage.Value{"Flag__c": storage.BooleanValue(false)}},
		"never set": {Object: "Node__c", Fields: map[string]storage.Value{}},
	}
	for _, c := range []struct {
		operation, value string
		checked          bool // The record that the filter finds is the checked one.
	}{
		{"equals", "true", true}, {"equals", "false", false}, {"equals", "False", false}, {"equals", "True", true},
		{"notequal", "true", false}, {"notequal", "false", true}, {"notEqual", "False", true}, {"notEqual", "True", false},
	} {
		item := storage.WorkflowCriteriaItem{Field: "Flag__c", Operation: c.operation, Value: c.value}
		for name, record := range records {
			for place, compare := range map[string]func() (bool, bool){
				"Get": func() (bool, bool) {
					return engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
				},
				"Update": func() (bool, bool) {
					return engine.evaluateFlowRecordUpdateCriterion(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
				},
				"Delete": func() (bool, bool) {
					return engine.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition, storage.ObjectDefinition{}, storage.Record{}, nil)
				},
				"workflow rule": func() (bool, bool) {
					return evaluateWorkflowRule(storage.WorkflowRule{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition, &org)
				},
				"shared criteria": func() (bool, bool) { return evaluateWorkflowCriteria(item, record, definition, "") },
			} {
				want := c.checked == (name == "checked")
				if got, known := compare(); !known || got != want {
					t.Errorf("%s, Flag__c %s %s, %s: found %t (known %t), want %t", place, c.operation, c.value, name, got, known, want)
				}
			}
		}
	}
	// A checked box that an older version of a package stored under its short name, or
	// that is stored in another letter case, stays checked.
	packaged := storage.ObjectDefinition{APIName: "Node__c", Fields: map[string]storage.Field{"pkg__Flag__c": {APIName: "pkg__Flag__c", Type: storage.FieldBoolean}}}
	for _, stored := range []string{"Flag__c", "PKG__flag__c"} {
		record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{stored: storage.BooleanValue(true)}}
		for operation, want := range map[string]bool{"equals": true, "notEqual": false} {
			item := storage.WorkflowCriteriaItem{Field: "pkg__Flag__c", Operation: operation, Value: "true"}
			if got, known := evaluateWorkflowCriteria(item, record, packaged, ""); !known || got != want {
				t.Errorf("pkg__Flag__c %s true, stored as %s: found %t (known %t), want %t", operation, stored, got, known, want)
			}
		}
	}
	// Other values and fields go on as before: "1" in a rule counts as true.
	one := storage.WorkflowCriteriaItem{Field: "Flag__c", Operation: "equals", Value: "1"}
	if got, known := evaluateWorkflowCriteria(one, records["checked"], definition, ""); !known || !got {
		t.Errorf("Flag__c equals 1, checked: found %t (known %t), want true", got, known)
	}
}
