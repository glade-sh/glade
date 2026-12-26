package vm

import (
	"errors"
	"testing"
)

// Object.toString outside a VM has no display state, so a self-referencing
// collection fails there instead of overflowing the stack.
func selfReferencingCollections() map[string]Value {
	selfMap := Map()
	selfMap.Coll.GetMap()["self"] = selfMap
	selfList := List(Null)
	selfList.Coll.GetList()[0] = selfList
	selfSet := Set(Null)
	selfSet.Coll.GetSet()[0] = selfSet
	return map[string]Value{"Map": selfMap, "List": selfList, "Set": selfSet}
}

func assertRecursiveCollectionDisplayError(t *testing.T, err error) {
	t.Helper()
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Message != recursiveCollectionDisplayMessage {
		t.Fatalf("want the crash-guard error, got %v", err)
	}
}

func TestCollectionDisplayGuardToString(t *testing.T) {
	for name, value := range selfReferencingCollections() {
		t.Run(name, func(t *testing.T) {
			_, handled, err := callObjectMember(value, "toString", nil)
			if !handled {
				t.Fatal("toString was not handled")
			}
			assertRecursiveCollectionDisplayError(t, err)
		})
	}
}

// NATIVE a collection inside itself class-object-display/org.tsv UwCat selfL, selfM
func TestSelfReferencingCollectionConcatenation(t *testing.T) {
	want := map[string]string{
		"Map":  "text {self=(already output)}",
		"List": "text ((already output))",
		"Set":  "text {(already output)}",
	}
	for name, value := range selfReferencingCollections() {
		t.Run(name, func(t *testing.T) {
			got, err := New(nil).evalBinary("+", String("text "), value, &Result{})
			if err != nil || got.Text != want[name] {
				t.Fatalf("got %q, %v; want %q", got.Text, err, want[name])
			}
		})
	}
}

// Control: nested collections print in full; one printed before does not.
func TestNestedCollectionDisplay(t *testing.T) {
	inner := List(Int(1), String("a"))
	outer := Map()
	outer.Coll.GetMap()["inner"] = List(Int(1))
	for name, test := range map[string]struct {
		value Value
		want  string
	}{
		"nested-list":  {List(inner, Int(2)), "((1, a), 2)"},
		"shared-list":  {List(inner, inner), "((1, a), (already output))"},
		"nested-map":   {outer, "{inner=(1)}"},
		"empty-nested": {List(List(), List(), Int(2)), "((), (), 2)"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := New(nil).displayString(test.value, &Result{})
			if err != nil || got != test.want {
				t.Fatalf("got %q, %v; want %q", got, err, test.want)
			}
		})
	}
}
