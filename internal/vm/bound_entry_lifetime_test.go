package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A standard object can come to an org in the middle of a test, with the first
// query or insert that uses it. The interpreter then asks anew what the names of
// a method mean, at the next call. The kept way into a method has to do so, too.
func TestKeptEntryFollowsTheObjectsOfTheOrg(t *testing.T) {
	defer SetTypeContextVerification(false)()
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
	method := Method{Name: "Worker.run", ClassName: "Worker", IsStatic: true, APIVersion: "67.0", Program: collisionProgram(t, "Integer n = 1; n++;")}
	method.Program.Source = "Integer n = 1; n++;"
	enter := func() (c *bcallee) {
		inClass(machine, "Worker", func() { c = machine.callee(&method) })
		if c == nil {
			t.Fatal("the method has no way in")
		}
		return c
	}
	first := enter()
	if enter() != first {
		t.Error("nothing has changed, and the way in is another")
	}
	machine.Org.Objects["ContactFeed"] = storage.ObjectState{}
	after := enter()
	if after.ctx == first.ctx {
		t.Error("the org has another object, and the method keeps what its names meant before")
	}
	if after.unit != first.unit {
		t.Error("the body is bound again")
	}
	if enter() != after {
		t.Error("the new way in is not kept")
	}
}
