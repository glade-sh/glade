package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestColdRetailInsertRejectsAssessmentTaskDefinitionIDForCustomLookup(t *testing.T) {
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise, "EinsteinVisits"})
	org.Objects["JuniperParent__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "JuniperParent__c", KeyPrefix: "a01",
	}}
	org.Objects["JuniperRow__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "JuniperRow__c", KeyPrefix: "a02",
		Fields: map[string]storage.Field{
			"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"JuniperParent__c"}},
		},
		Relations: []storage.Relationship{{Field: "Parent__c", ParentObjects: []string{"JuniperParent__c"}, SetNullOnDelete: true}},
	}}
	// The catalog describe gives AssessmentTaskDefinition prefix 0Z4. The
	// custom_lookup_missing_insert/neighbor-g5-11 capture rejects a known
	// foreign prefix even when no record with that ID has been inserted.
	foreign := storage.ID18("0Z4000000000001")
	engine := NewEngine(&org)
	engine.Options.ApexValidateCustomLookupInsert = true
	result := engine.Insert([]storage.Record{{Object: "JuniperRow__c", Fields: map[string]storage.Value{
		"Parent__c": storage.IDValue(storage.ID(foreign)),
	}}})[0]
	if result.Success || result.StatusCode != "FIELD_INTEGRITY_EXCEPTION" ||
		!slices.Equal(result.Fields, []string{"Parent__c"}) || result.Error != "Parent__c: id value of incorrect type: "+foreign {
		t.Fatalf("insert with AssessmentTaskDefinition ID: %+v", result)
	}
	if _, installed := org.Objects["AssessmentTaskDefinition"]; installed {
		t.Fatal("checking the foreign ID installed its object in the discovery inventory")
	}

	// Once DML creates a definition, the same engine must see its live row.
	// assessment_task_definition_type/org.tsv records this definitionOnly case.
	parent := engine.Insert([]storage.Record{{Object: "AssessmentTaskDefinition", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Synthetic definition"), "TaskType": storage.StringValue("Other"),
	}}})[0]
	if !parent.Success {
		t.Fatal(parent)
	}
	task := engine.Insert([]storage.Record{{Object: "AssessmentTask", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Synthetic task"), "AssessmentTaskDefinitionId": storage.IDValue(parent.ID),
	}}})[0]
	if !task.Success {
		t.Fatal(task)
	}
	if got := org.Objects["AssessmentTask"].Records[task.ID].Fields["TaskType"]; got.Kind != storage.ValueString || got.String != "Other" {
		t.Fatalf("stored TaskType = %v, want Other", got)
	}
}
