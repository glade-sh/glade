package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Assigned defaults: omission keeps the existing engine path. An explicit null
// RecordTypeId with a profile default is rejected (native rows
// record_type_id_null_insert_default, APIs 62, 67 and 68), and so is the Master
// token in Apex modes (record_type_visibility profile rows).
func TestApexRecordTypeInsertPreservesAssignedDefaults(t *testing.T) {
	for _, mode := range []string{"", "SYSTEM_MODE", "USER_MODE"} {
		t.Run(mode, func(t *testing.T) {
			org := testOrg()
			const realID storage.ID = "012000000000101AAA"
			org.Objects["ScopedRecord__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
				APIName: "ScopedRecord__c", KeyPrefix: "a01",
				Fields: map[string]storage.Field{
					"Name":         {APIName: "Name", Type: storage.FieldString},
					"RecordTypeId": {APIName: "RecordTypeId", Type: storage.FieldReference, ReferenceTo: []string{"RecordType"}},
				},
				RecordTypes: []storage.RecordTypeInfo{{ID: realID, DeveloperName: "Assigned", Active: true, Available: true, Default: true}},
			}, Records: map[storage.ID]storage.Record{}}
			org.Objects["RecordType"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "RecordType", KeyPrefix: "012"}, Records: map[storage.ID]storage.Record{realID: {Object: "RecordType", ID: realID}}}
			engine := NewEngine(&org)
			engine.Options.ApexRecordTypeInsertMode = mode
			results := engine.Insert([]storage.Record{
				{Object: "ScopedRecord__c", Fields: map[string]storage.Value{"Name": storage.StringValue("Omitted")}},
				{Object: "ScopedRecord__c", Fields: map[string]storage.Value{"Name": storage.StringValue("Null")}, ExplicitNulls: map[string]bool{"RecordTypeId": true}},
				{Object: "ScopedRecord__c", Fields: map[string]storage.Value{"Name": storage.StringValue("Master"), "RecordTypeId": storage.IDValue("012000000000000AAA")}},
			})
			for index, result := range results {
				if index == 2 && mode != "" {
					if result.Success || result.StatusCode != "INVALID_CROSS_REFERENCE_KEY" {
						t.Fatalf("Master token with a default = %#v", result)
					}
					continue
				}
				if index == 1 {
					if result.Success || result.StatusCode != "INVALID_CROSS_REFERENCE_KEY" {
						t.Fatalf("explicit null with a default = %#v", result)
					}
					continue
				}
				if !result.Success {
					t.Fatalf("assigned-default row %d: %#v", index, result)
				}
			}
			omitted := org.Objects["ScopedRecord__c"].Records[results[0].ID]
			value, _ := omitted.GetField("RecordTypeId")
			if !storage.IDsEqual(idFromStorageValue(value), realID) {
				t.Fatalf("omitted assigned default = %#v", value)
			}
		})
	}
}

func TestInsertRecordTypeDefaultRespectsLegacyNullMarker(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	const typeID storage.ID = "012000000000101AAA"
	definition := storage.ObjectDefinition{
		APIName: "ScopedRecord__c",
		RecordTypes: []storage.RecordTypeInfo{{
			ID: typeID, DeveloperName: "Assigned", Active: true, Available: true, Default: true,
		}},
	}
	for _, field := range []string{"RecordTypeId", "recordtypeid"} {
		t.Run(field, func(t *testing.T) {
			record := storage.Record{Object: definition.APIName, ExplicitNulls: map[string]bool{field: true}}
			engine.applyDefaultRecordTypeID(definition.APIName, definition, &record)
			if value, present := record.GetField("RecordTypeId"); present {
				t.Fatalf("explicit null marker was defaulted to %v", value)
			}
		})
	}
}

func TestRecordTypeSelectionPrefersExactImportedID(t *testing.T) {
	const short storage.ID = "012000000000101"
	long := storage.ID(storage.ID18(string(short)))
	for _, tc := range []struct {
		name         string
		exact, alias storage.ID
	}{
		{"short exact", short, long},
		{"checksum exact", long, short},
	} {
		t.Run(tc.name, func(t *testing.T) {
			definition := storage.ObjectDefinition{
				APIName: "ScopedRecord__c",
				RecordTypes: []storage.RecordTypeInfo{
					{ID: tc.alias, Unavailable: true, PicklistDefaults: map[string]string{"Status__c": "Other"}},
					{ID: tc.exact, Available: true, PicklistDefaults: map[string]string{"Status__c": "Exact"}},
				},
			}
			if recordTypeUnavailable(definition, tc.exact) {
				t.Error("availability came from the other imported record type")
			}
			record := storage.Record{Fields: map[string]storage.Value{"RecordTypeId": storage.IDValue(tc.exact)}}
			field := storage.Field{APIName: "Status__c", Type: storage.FieldPicklist}
			if got, ok := storage.DefaultValueForRecordField(definition, record, field); !ok || got.String != "Exact" {
				t.Errorf("picklist default=%v, exists=%t; want Exact", got, ok)
			}
		})
	}
}

func TestUpdateRecordTypeDefaultClearsLegacyNullMarker(t *testing.T) {
	const typeID storage.ID = "012000000000101AAA"
	definition := storage.ObjectDefinition{
		APIName: "ScopedRecord__c",
		RecordTypes: []storage.RecordTypeInfo{{
			ID: typeID, DeveloperName: "Assigned", Active: true, Available: true, Default: true,
		}},
	}
	record := storage.Record{Object: definition.APIName, ExplicitNulls: map[string]bool{"recordtypeid": true}}
	applyUpdateNullRecordTypeDefault(definition, &record)
	if got, ok := record.GetField("RecordTypeId"); !ok || got.ID != typeID {
		t.Fatalf("defaulted RecordTypeId=%v, exists=%t; want the profile default", got, ok)
	}
	if record.HasExplicitNull("RecordTypeId") {
		t.Fatal("legacy explicit null still shadows the defaulted record type")
	}
}
