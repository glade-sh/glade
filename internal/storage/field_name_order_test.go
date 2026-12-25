package storage

import "testing"

// Names that match several fields have one answer, the first in the order of
// the field names. No captured row shows which one Salesforce takes.
func TestAmbiguousFieldNamesHaveOneAnswer(t *testing.T) {
	definition := ObjectDefinition{APIName: "Trip__c", Fields: map[string]Field{}}
	for name, kind := range map[string]FieldType{
		"Total__c": FieldDecimal, "TOTAL__c": FieldDecimal, "total__C": FieldDecimal,
		"b__Place__c": FieldLocation, "a__Place__c": FieldLocation, "c__Place__c": FieldLocation,
		"SITE__c": FieldLocation, "Site__C": FieldLocation, "Other__c": FieldString,
	} {
		definition.Fields[name] = Field{APIName: name, Type: kind}
	}
	for range 500 {
		for name, want := range map[string]string{
			"ns__toTAL__c":          "TOTAL__c",
			"toTAL__c":              "TOTAL__c",
			"Place__Latitude__s":    "a__Place__Latitude__s",
			"Place__Longitude__s":   "a__Place__Longitude__s",
			"d__Place__Latitude__s": "a__Place__Latitude__s",
		} {
			if got, ok := ResolveFieldName(definition, "", name); !ok || got != want {
				t.Fatalf("%s = %q, %v, want %q", name, got, ok, want)
			}
		}
		component, ok := ResolveLocationComponentField(definition, "", "site__Latitude__s")
		if !ok || component.CompoundFieldName != "SITE__c" {
			t.Fatalf("site__Latitude__s belongs to %q, %v", component.CompoundFieldName, ok)
		}
	}
}
