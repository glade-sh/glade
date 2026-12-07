package storage

import "testing"

func TestStandardFieldLookupMatchesFieldResolution(t *testing.T) {
	definition := ObjectDefinition{Fields: map[string]Field{
		"Name":         {},
		"Key":          {},
		"pkg__Cost__c": {},
		"Place__c":     {Type: FieldLocation},
		"alpha":        {},
		"ALPHA":        {},
	}}
	var lookup standardFieldLookup
	check := func(name string) {
		t.Helper()
		want, exists := ResolveFieldName(definition, "", name)
		got, ok := lookup.resolve(&definition, name)
		if got != want || ok != exists {
			t.Fatalf("resolve(%q) = (%q, %v), want (%q, %v)", name, got, ok, want, exists)
		}
	}
	check("Absent")
	check("name")
	check("Key")
	check("Missing")
	if lookup.indexed {
		t.Fatal("two misses built the folded index")
	}
	for _, name := range []string{"Unknown", "Unlisted"} {
		check(name)
	}
	if !lookup.indexed {
		t.Fatal("repeated misses did not build the folded index")
	}
	for _, name := range []string{"Absent", "name", "Key", "iD", "Cost__c", "Place__Latitude__s", "alpha", "ALPHA", ""} {
		check(name)
	}
	// A folded collision goes through ResolveFieldName. Either spelling is
	// a valid first match in the underlying field map.
	if got, ok := lookup.resolve(&definition, "Alpha"); !ok || (got != "alpha" && got != "ALPHA") {
		t.Fatalf("ambiguous folded match resolved to (%q, %v)", got, ok)
	}
	definition.Fields["NewField"] = Field{}
	lookup.inserted("NewField")
	check("newfield")
	delete(definition.Fields, "NewField")
	check("newfield")
}
