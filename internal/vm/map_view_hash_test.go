package vm

import (
	"slices"
	"testing"
)

// A view of a map made with Id keys never moves its entries to other slots: the
// map that made them has to find them again.
func TestObjectViewKeepsTheSlotsOfAnIdMap(t *testing.T) {
	machine := New(nil)
	id := platformScalar("Id", "001000000000001AAA")
	made := typedMap("Map<Id,Integer>")
	raw := mapKey(id)
	made.Coll.GetMap()[raw] = Int(1)
	made.Coll.GetMapKeys()[raw] = id
	made.AddMapOrder(raw)
	view, err := machine.coerceAssignable("Map<Object,Object>", made)
	if err != nil {
		t.Fatal(err)
	}
	if got := orderedValueMapKeys(made); !slices.Equal(got, []string{raw}) {
		t.Errorf("the map's slots are %q, want %q", got, raw)
	}
	for name, holder := range map[string]Value{"map": made, "view": view} {
		key, err := machine.resolvedMapLookupKey(holder, id)
		if err != nil || key != raw {
			t.Errorf("%s looks up %q (%v), want %q", name, key, err, raw)
		}
	}
}
