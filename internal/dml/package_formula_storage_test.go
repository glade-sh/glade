package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPackageFormulaStorage(t *testing.T) {
	def := storage.ObjectDefinition{APIName: "Thing__c", Fields: map[string]storage.Field{
		"lib__Value__c": {APIName: "lib__Value__c", Type: storage.FieldString},
		"Text__c":       {APIName: "Text__c", Type: storage.FieldCalculated, DisplayType: "TEXT", Formula: "lib__Value__c"},
	}}
	row := storage.Record{Object: def.APIName, Fields: map[string]storage.Value{"Value__c": storage.StringValue("old")}}
	parser := formulaParser{org: &storage.OrgState{}, definition: def}
	if got := parser.valueForRecordField(row, "Text__c"); got.kind != formulaString || got.text != "old" {
		t.Errorf("formula = %+v", got)
	}
}

func TestPackageFormulaStorageBoundaries(t *testing.T) {
	def := storage.ObjectDefinition{APIName: "Thing__c", Fields: map[string]storage.Field{
		"lib__Value__c":  {APIName: "lib__Value__c", Type: storage.FieldString},
		"lib__Parent__c": {APIName: "lib__Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Thing__c"}},
	}}
	parent := storage.Record{Object: def.APIName, ID: "parent", Fields: map[string]storage.Value{"Value__c": storage.StringValue("old")}}
	org := storage.NewOrgState()
	org.Objects[def.APIName] = storage.ObjectState{Definition: def, Records: map[storage.ID]storage.Record{parent.ID: parent}}
	row := storage.Record{Object: def.APIName, Fields: map[string]storage.Value{"Parent__c": storage.IDValue(parent.ID), "Value__c": storage.StringValue("old")}}
	parser := formulaParser{org: &org, definition: def}
	if got := parser.valueForRecordField(row, "lib__Parent__r.lib__Value__c"); got.kind != formulaString || got.text != "old" {
		t.Errorf("related formula = %+v", got)
	}
	if got, ok := sourceRecordResolvedFieldValue(row, def, "", "lib__Value__c"); !ok || got.String != "old" {
		t.Errorf("flow value = %v, %t", got, ok)
	}
	row.ExplicitNulls = map[string]bool{"lib__Value__c": true}
	if got := parser.valueForRecordField(row, "lib__Value__c"); got.kind != formulaNull {
		t.Errorf("explicit null = %+v", got)
	}
	row.ExplicitNulls = nil
	def.Fields["Value__c"] = storage.Field{APIName: "Value__c", Type: storage.FieldString}
	if got := parser.valueForRecordField(row, "lib__Value__c"); got.kind != formulaNull {
		t.Errorf("read local column = %+v", got)
	}
	row.Fields["lib__Value__c"] = storage.StringValue("package")
	if got := parser.valueForRecordField(row, "lib__Value__c"); got.text != "package" {
		t.Errorf("package column = %+v", got)
	}
	delete(row.Fields, "Value__c")
	if got := parser.valueForRecordField(row, "Value__c"); got.kind != formulaNull {
		t.Errorf("local formula read package column = %+v", got)
	}
}
