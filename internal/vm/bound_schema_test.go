package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Each rollback that takes objects away gives the org a schema number of its
// own. The bodies bound under it are kept with the machine, not for good.
func TestBoundBodiesOfRestoredOrgsAreNotShared(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	org.RuntimeSchemaStamp = "stamped"
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{Name: "Worker"}); err != nil {
		t.Fatal(err)
	}
	machine.FreezeClassLookup()
	machine.Org.RuntimeSchemaStamp = "stamped"
	method := Method{Name: "Worker.run", ClassName: "Worker", IsStatic: true, APIVersion: "67.0", Program: collisionProgram(t, "Integer n = 1; n++;")}
	first := &method.Program.Instructions[0]
	bind := func() (unit *bunit) {
		inClass(machine, "Worker", func() { unit = machine.sharedUnit(&method, machine.typeContextHere(), first) })
		return unit
	}
	kept := func() (n int) {
		machine.frozenClassLookup.rootGeneration().units.Range(func(any, any) bool { n++; return true })
		return n
	}
	before := bind()
	if bind() != before || kept() != 1 {
		t.Fatalf("the body is bound again, or %d bodies are shared", kept())
	}
	for range 3 * boundFew {
		machine.Org.InvalidateRuntimeGeneration()
		if unit := bind(); unit == before || bind() != unit {
			t.Fatal("a new state of the schema has the old body, or binds it each time")
		}
	}
	if n := kept(); n > boundFew {
		t.Errorf("%d bodies are kept with the classes", n)
	}
}

// A test method runs once, so its body goes with the machine that ran it. The
// bodies it calls stay with the classes.
func TestBoundBodiesOfTestMethodsAreNotShared(t *testing.T) {
	machine := New(nil)
	machine.SetTraceEnabled(false)
	org := storage.NewOrgState()
	org.RuntimeSchemaStamp = "stamped"
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{Name: "Worker"}); err != nil {
		t.Fatal(err)
	}
	machine.FreezeClassLookup()
	machine.Org.RuntimeSchemaStamp = "stamped"
	for _, c := range []struct {
		modifiers []string
		shared    int
	}{{[]string{"@IsTest"}, 0}, {[]string{"@isTest(SeeAllData=true)"}, 0}, {[]string{"testMethod"}, 0}, {[]string{"@TestSetup"}, 0}, {[]string{"public"}, 1}} {
		method := Method{Name: "Worker.run", ClassName: "Worker", IsStatic: true, APIVersion: "67.0", Modifiers: c.modifiers, Program: collisionProgram(t, "Integer n = 1; n++;")}
		method.Program.Source = "Integer n = 1; n++;"
		inClass(machine, "Worker", func() {
			if unit := machine.boundUnit(&method); unit == nil || machine.boundUnit(&method) != unit {
				t.Errorf("%q: the body is not bound, or bound at each call: %q", c.modifiers, machine.boundBlocked(&method))
			}
		})
		shared := 0
		machine.frozenClassLookup.rootGeneration().units.Range(func(any, any) bool { shared++; return true })
		if shared != c.shared {
			t.Errorf("%q: %d bodies are kept with the classes, want %d", c.modifiers, shared, c.shared)
		}
	}
}
