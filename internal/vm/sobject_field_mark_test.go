package vm

import (
	"strings"
	"testing"
)

// The key a marker lookup builds is the key the marker was stored under, for
// every spelling and length of a name.
func TestSObjectFieldMarkFindsStoredNames(t *testing.T) {
	names := []string{"Name", "Has_Data__c", "ns__Field_1__c", "\u00c4mter__c", "\u212a", strings.Repeat("Long", 40)}
	for _, name := range names {
		record := Value{Kind: ValueObject, Type: "Account"}
		markDefaultedSObjectField(&record, name)
		for _, spelling := range []string{name, strings.ToLower(name), strings.ToUpper(name)} {
			stored := record.Fields[sobjectDefaultedFieldsField].Coll.GetMap()
			_, want := stored[mapKey(String(strings.ToLower(spelling)))]
			if _, got := sobjectFieldMark(stored, spelling); got != want {
				t.Errorf("%q stored as %q: found %t, want %t", spelling, name, got, want)
			}
		}
		if !isDefaultedSObjectField(record, name) || isDefaultedSObjectField(record, name+"x") {
			t.Errorf("%q: wrong marker answer", name)
		}
	}
	record := Value{Kind: ValueObject, Type: "Account"}
	markDefaultedSObjectField(&record, "Name")
	if allocs := testing.AllocsPerRun(100, func() { isDefaultedSObjectField(record, "NAME") }); allocs != 0 {
		t.Errorf("a marker lookup allocates %.0f times", allocs)
	}
}
