package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Of several values that a flow may not store, the first by field name is reported,
// in every run. No captured row has two.
func TestRefusedValueOfAFlowIsTheFirstByName(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	definition := storage.ObjectDefinition{APIName: "Row__c", Fields: map[string]storage.Field{}}
	record := storage.Record{Object: "Row__c", ID: "a01000000000001AAA", Fields: map[string]storage.Value{}}
	for _, name := range []string{"D__c", "B__c", "C__c", "A__c"} {
		definition.Fields[name] = storage.Field{APIName: name, Label: name, Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 4, ScaleSpecified: true}
		record.Fields[name] = storage.DecimalValue("123457")
	}
	for range 50 {
		err := engine.checkStoredValues(storedValues{writer: ownRecordFlowWriter, definition: definition, record: &record})
		if err == nil {
			t.Fatal("the values were taken")
		}
		if result := resultFromError(record.ID, err); !strings.Contains(result.Error, "A__c") {
			t.Fatalf("reported %s", result.Error)
		}
	}
}
