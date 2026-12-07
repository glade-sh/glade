package vm

import (
	"fmt"
	"testing"
)

func TestDeepAcyclicSuperclassPreservesImmediateParentField(t *testing.T) {
	machine := New(nil)
	for depth := 0; depth <= 257; depth++ {
		class := Class{Name: fmt.Sprintf("Layer%d", depth)}
		if depth != 0 {
			class.SuperClass = fmt.Sprintf("Layer%d", depth-1)
		}
		if depth == 256 {
			class.Fields = map[string]Field{"value": {Name: "value", Type: "Integer"}}
		}
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	field, owner, found := machine.lookupField("Layer257", "value")
	if !found || owner != "Layer256" || field.Type != "Integer" {
		t.Fatalf("leaf field = %v, owner = %q, found = %t", field, owner, found)
	}
}

func TestSuperclassCycleThroughEnclosingClassLookupTerminates(t *testing.T) {
	machine := New(nil)
	for _, class := range []Class{
		{Name: "Outer", SuperClass: "Outer.Inner"},
		{Name: "Outer.Inner", SuperClass: "Outer"},
		{Name: "Acyclic", SuperClass: "Acyclic.Inner"},
		{Name: "Acyclic.Inner", SuperClass: "Base"},
		{Name: "Base"},
	} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Outer", "Outer.Inner", "Outer"} {
		if got := machine.superClassName(name); got != "" {
			t.Errorf("cyclic superclass of %s = %q", name, got)
		}
	}
	for _, tc := range []struct{ name, parent string }{
		{"Acyclic", "Acyclic.Inner"},
		{"Acyclic.Inner", "Base"},
		{"Acyclic", "Acyclic.Inner"},
	} {
		if got := machine.superClassName(tc.name); got != tc.parent {
			t.Errorf("superclass of %s = %q, want %q", tc.name, got, tc.parent)
		}
	}
}
