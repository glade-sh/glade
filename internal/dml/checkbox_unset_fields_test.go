package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Opportunity.HasOpportunityLineItem is computed by Salesforce and never set here, so
// its stored false says nothing. It keeps the answer of 0.5.4; a custom checkbox of the
// same object has the repaired one.
func TestCheckboxNeverSetComparesAsBefore(t *testing.T) {
	definition := storage.ObjectDefinition{APIName: "Opportunity", Fields: map[string]storage.Field{
		"HasOpportunityLineItem": {APIName: "HasOpportunityLineItem", Type: storage.FieldBoolean},
		"Flag__c":                {APIName: "Flag__c", Type: storage.FieldBoolean},
	}}
	for _, c := range []struct {
		field, operation string
		stored, want     bool
	}{
		{"HasOpportunityLineItem", "equals", false, false},
		{"HasOpportunityLineItem", "equals", true, true},
		{"HasOpportunityLineItem", "notEqual", false, true},
		{"HasOpportunityLineItem", "notEqual", true, false},
		{"Flag__c", "equals", false, true},
		{"Flag__c", "equals", true, false},
		{"Flag__c", "notEqual", false, false},
		{"Flag__c", "notEqual", true, true},
	} {
		record := storage.Record{Object: "Opportunity", Fields: map[string]storage.Value{c.field: storage.BooleanValue(c.stored)}}
		item := storage.WorkflowCriteriaItem{Field: c.field, Operation: c.operation, Value: "false"}
		if got, known := evaluateWorkflowCriteria(item, record, definition, ""); !known || got != c.want {
			t.Errorf("%s %s false, stored %t: found %t (known %t), want %t", c.field, c.operation, c.stored, got, known, c.want)
		}
	}
	if checkboxUnsetFields["Case"]["IsClosed"] {
		t.Error("Case.IsClosed is derived from Status and must be compared")
	}
}
