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
}

// The rule holds for every standard object of the schema, whichever file defines it.
// A custom field and a field that the engine sets are not affected.
func TestCheckboxAnswersAsBeforeForStandardObjects(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"WorkOrder", "WorkOrderLineItem", "EmailMessage", "Opportunity", "Case", "Task"} {
		storage.EnsureStandardObject(&org, name)
	}
	for _, c := range []struct {
		object, field string
		before        bool
	}{
		{"WorkOrder", "IsClosed", true},
		{"WorkOrderLineItem", "IsClosed", true},
		{"EmailMessage", "HasAttachment", true},
		{"Opportunity", "HasOpportunityLineItem", true},
		{"Opportunity", "IsClosed", false},
		{"Case", "IsClosed", false},
		{"Case", "IsDeleted", false},
		{"Task", "IsHighPriority", false},
	} {
		definition := org.Objects[c.object].Definition
		if _, ok := definition.Fields[c.field]; !ok {
			t.Errorf("%s has no field %s", c.object, c.field)
			continue
		}
		if got := checkboxAnswersAsBefore(definition, c.field); got != c.before {
			t.Errorf("%s.%s answers as before %t, want %t", c.object, c.field, got, c.before)
		}
	}
	custom := storage.ObjectDefinition{APIName: "WorkOrder", Fields: map[string]storage.Field{"IsUrgent__c": {APIName: "IsUrgent__c", Type: storage.FieldBoolean}}}
	if checkboxAnswersAsBefore(custom, "IsUrgent__c") {
		t.Error("a custom field answers as before")
	}
	record := storage.Record{Object: "WorkOrder", Fields: map[string]storage.Value{"IsClosed": storage.BooleanValue(false)}}
	item := storage.WorkflowCriteriaItem{Field: "IsClosed", Operation: "equals", Value: "false"}
	if got, _ := evaluateWorkflowCriteria(item, record, org.Objects["WorkOrder"].Definition, ""); got {
		t.Error("IsClosed equals false finds a work order, which 0.5.4 did not")
	}
}
