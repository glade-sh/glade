package vm

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A default that does not depend on the record is the same with the record at
// hand and without it, for every type and text.
func TestDefaultWithoutTheRecordIsTheSame(t *testing.T) {
	machine := describeShareUnprimed()
	record := Object("Widget__c")
	record.Fields["Status__c"], record.Fields["Name"] = String("Open"), String("one")
	types := []storage.FieldType{storage.FieldString, storage.FieldBoolean, storage.FieldInteger, storage.FieldDecimal, storage.FieldReference,
		storage.FieldPicklist, storage.FieldMultiPicklist, storage.FieldDate, storage.FieldDateTime, storage.FieldTime, storage.FieldID, storage.FieldAny, storage.FieldSummary}
	texts := []string{"", " ", "true", "FALSE", "7", "7.5", "text", "'quoted'", "\"quoted\"", "null", "two words", "a,b", "IF(true, 1, 2)", "1 + 1", "$RecordType.Name", "$User.Id", "-7", "2026-12-24", "a & b",
		// Names and operators that the formula evaluator is never asked about.
		"Status__c", "Name", "RecordTypeId", "RecordType.Name", "recordtype.developername", "NOT Done__c", "a || b", "!Done__c", "IF", "TODAY", "NULL"}
	choices := []storage.PicklistValue{{Value: "One", Active: true}, {Value: "Two", Active: true, Default: true}, {Value: "$RecordType.Name", Active: true}}
	withTypes := machine.Org.Objects["Widget__c"].Definition
	withoutTypes := withTypes
	withoutTypes.RecordTypes = nil
	short := 0
	for _, definition := range []storage.ObjectDefinition{withTypes, withoutTypes} {
		for _, fieldType := range types {
			for _, text := range texts {
				for _, metadata := range []bool{false, true} {
					for _, loaded := range []bool{false, true} {
						field := storage.Field{APIName: "Probe__c", Type: fieldType, DefaultValue: text, DefaultValueFromMetadata: metadata, PicklistValues: choices}
						if defaultValueReadsRecord(definition, field) {
							continue
						}
						short++
						want, wantOK := machine.defaultValueFromRecord(definition, record, field, loaded)
						got, ok := storage.DefaultValueForField(field)
						if ok != wantOK || !reflect.DeepEqual(got, want) {
							t.Errorf("%s %q, record types %d: %v %v, with the record %v %v", fieldType, text, len(definition.RecordTypes), got, ok, want, wantOK)
						}
					}
				}
			}
		}
	}
	if short < 500 {
		t.Fatalf("only %d defaults need no record", short)
	}
}

func TestPlainDefaultConvertsNoRecord(t *testing.T) {
	machine := describeShareUnprimed()
	definition := machine.Org.Objects["Widget__c"].Definition
	record := Object("Widget__c")
	record.Fields["Name"] = String("one")
	for _, field := range []storage.Field{{APIName: "Note__c", Type: storage.FieldString}, {APIName: "Done__c", Type: storage.FieldBoolean, DefaultValue: "false"}} {
		if allocations := testing.AllocsPerRun(20, func() { machine.defaultValueForNewSObjectField(definition, record, field, false) }); allocations > 2 {
			t.Errorf("the default of %s allocates %.0f times", field.APIName, allocations)
		}
	}
}
