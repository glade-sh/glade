package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Two records of an older version share a unique number. Each can be saved while
// it keeps the number, and no third record gets it.
func TestSharedUniqueValueStaysEditable(t *testing.T) {
	org := storage.NewOrgState()
	object := storage.NewObjectState(storage.ObjectDefinition{APIName: "Item__c", KeyPrefix: "a00", Fields: map[string]storage.Field{
		"Name":   {APIName: "Name", Type: storage.FieldString},
		"Num__c": {APIName: "Num__c", Type: storage.FieldDecimal, Unique: true},
	}})
	for _, id := range []storage.ID{"a00000000000001", "a00000000000002"} {
		object.PutRecord(id, storage.Record{ID: id, Object: "Item__c", Fields: map[string]storage.Value{"Name": storage.StringValue("A"), "Num__c": storage.DecimalValue("7")}})
	}
	org.Objects["Item__c"] = object
	storage.RebuildIndexes(&org)
	engine := NewEngine(&org)
	for _, fields := range []map[string]storage.Value{
		{"Name": storage.StringValue("B")},
		{"Name": storage.StringValue("C"), "Num__c": storage.DecimalValue("7")},
	} {
		if got := engine.Update([]storage.Record{{Object: "Item__c", ID: "a00000000000001", Fields: fields}})[0]; !got.Success {
			t.Errorf("update of %v: %s", fields, got.Error)
		}
	}
	if got := engine.Insert([]storage.Record{{Object: "Item__c", Fields: map[string]storage.Value{"Name": storage.StringValue("D"), "Num__c": storage.DecimalValue("7")}}})[0]; got.Success || got.StatusCode != "DUPLICATE_VALUE" {
		t.Errorf("third record: %+v", got)
	}
	if got := engine.Update([]storage.Record{{Object: "Item__c", ID: "a00000000000001", Fields: map[string]storage.Value{"Num__c": storage.DecimalValue("8")}}})[0]; !got.Success {
		t.Errorf("new number: %s", got.Error)
	}
	if got := engine.Update([]storage.Record{{Object: "Item__c", ID: "a00000000000001", Fields: map[string]storage.Value{"Num__c": storage.DecimalValue("7")}}})[0]; got.Success {
		t.Error("the number of another record was taken back")
	}
}
