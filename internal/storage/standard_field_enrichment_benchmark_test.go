package storage

import "testing"

func BenchmarkEnrichStandardFieldsFromV2Describe(b *testing.B) {
	input := ObjectDefinition{
		APIName: "Account",
		Fields: map[string]Field{
			"Id":          {APIName: "Id", Type: FieldID},
			"Name":        {APIName: "Name", Type: FieldString},
			"Description": {APIName: "Description", Type: FieldString},
			"Industry":    {APIName: "Industry", Type: FieldPicklist},
			"Type":        {APIName: "Type", PicklistValuesConfigured: true},
		},
	}
	var got ObjectDefinition
	b.ReportAllocs()
	for b.Loop() {
		got = input.Clone()
		enrichStandardFieldsFromV2Describe(&got)
	}
	if len(got.Fields) != len(input.Fields) || len(got.Fields["Industry"].PicklistValues) == 0 {
		b.Fatal("unexpected enriched field set")
	}
}

// PermissionSet has a wide catalog of optional Boolean fields. Building its
// defaults hits the same sparse field merges as an Apex test org's setup.
func BenchmarkEnsureStandardPermissionSetFields(b *testing.B) {
	// A source field takes the same enrichment path as a project overlay.
	// Warm the process-wide catalog before timing fresh definitions.
	input := ObjectDefinition{
		APIName: "PermissionSet",
		Fields:  map[string]Field{"Example__c": {APIName: "Example__c", Type: FieldBoolean}},
	}
	warm := input.Clone()
	EnsureStandardObjectFields(&warm)
	b.ReportAllocs()
	for b.Loop() {
		definition := input.Clone()
		EnsureStandardObjectFields(&definition)
		if _, ok := definition.Fields["Id"]; !ok {
			b.Fatal("missing Id after PermissionSet enrichment")
		}
	}
}
