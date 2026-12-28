package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// NATIVE field_and_method_owners/org.tsv:2-5 throughParent and bothPrivate
func TestThisWritesTheFieldItReads(t *testing.T) {
	for _, tc := range []struct {
		name, owner, access, child, target string
	}{
		{"override", "Leaf", "public", "text", "this.text"},
		{"private", "Root", "private", "TEXT", "this.text"},
		{"bare", "Root", "private", "TEXT", "text"},
		{"sameSpelling", "Root", "private", "text", "this.text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := New(nil)
			for _, class := range []Class{
				{Name: "Root", APIVersion: "68.0", Fields: map[string]Field{
					"text": {Name: "text", Type: "String", Access: tc.access, InitialValue: String("old")},
				}},
				{Name: "Leaf", APIVersion: "68.0", SuperClass: "Root", Fields: map[string]Field{
					tc.child: {Name: tc.child, Type: "String", Access: tc.access},
				}},
			} {
				if err := machine.RegisterClass(class); err != nil {
					t.Fatal(err)
				}
			}
			obj, err := machine.constructValue("Leaf", nil, nil, &Result{})
			if err != nil {
				t.Fatal(err)
			}
			obj.Static = "Root"
			machine.Globals["this"] = obj
			inClass(machine, tc.owner, func() {
				if err := machine.assign(tc.target, String("new")); err != nil {
					t.Fatal(err)
				}
				for _, name := range []string{"text", "this.text"} {
					if got, err := machine.lookup(name); err != nil || got.Text != "new" {
						t.Errorf("%s after writing %s = %q, %v", name, tc.target, got.Text, err)
					}
				}
			})
			other, want := "Leaf", ""
			if tc.owner == "Leaf" {
				other, want = "Root", "old"
			}
			inClass(machine, other, func() {
				if got, err := machine.lookup("this.text"); err != nil || got.Text != want {
					t.Errorf("%s field = %q, %v, want %q", other, got.Text, err, want)
				}
			})
		})
	}
}

// With no constructor or initializer to run, the first allocation teaches
// the bound site how to make each subsequent object.
func TestBoundLearnsImplicitSubclassConstruction(t *testing.T) {
	machine := overloadMachine(t, "class Root\nclass Branch : Root\nclass Leaf : Branch")
	for _, name := range []string{"Root", "Branch", "Leaf"} {
		t.Run(name, func(t *testing.T) {
			first, err := machine.constructValue(name, nil, nil, &Result{})
			if err != nil {
				t.Fatal(err)
			}
			var site bnewSite
			site.learn(machine, &bpool{}, &bmade{}, first, nil, &ir.Expr{Kind: ir.ExprCall, Callee: "new:" + name})
			for range 3 {
				plan := site.learned(nil)
				if plan == nil || !plan.usable(machine, nil) {
					t.Fatal("allocation did not leave a usable construction plan")
				}
				next, err := machine.constructLearned(plan, nil, &Result{})
				if err != nil || next.Type != name || next.Ref == first.Ref || len(next.Fields) != 0 {
					t.Fatalf("new %s did not make a fresh empty instance: %v", name, err)
				}
				next.Fields["marker"] = String("used")
				first = next
			}
		})
	}
}

// A constructor above an implicit class runs during initialization. Even
// learning a plan must not execute that constructor a second time.
func TestBoundConstructionLeavesParentConstructorToInitializers(t *testing.T) {
	machine := overloadMachine(t, "class Root\nnew Root.Root()\nclass Branch : Root\nclass Leaf : Branch")
	for _, name := range []string{"Root", "Branch", "Leaf"} {
		if err := machine.ensureClassInitialized(name); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Branch", "Leaf"} {
		if plan := machine.newConstruction(&bpool{}, name, nil, &ir.Expr{Kind: ir.ExprCall, Callee: "new:" + name}); plan != nil {
			t.Errorf("plan for %s includes a constructor already run by the initializers", name)
		}
	}
}

// NATIVE field_and_method_owners/org.tsv:2-5,10-13 callType and calls
func TestDeclaredTypeOfCompetingStaticCalls(t *testing.T) {
	machine := overloadMachine(t, `
class OuterSource
class InnerSource
class Surrounding
class Surrounding.Part : OuterSource
class Ancestor
class Ancestor.Part : InnerSource
class Surrounding.Caller : Ancestor
`)
	for owner, typ := range map[string]string{"OuterSource": "Boolean", "InnerSource": "Integer"} {
		method := Method{Name: owner + ".read", ClassName: owner, Access: "public", IsStatic: true, ReturnType: typ}
		if err := machine.RegisterMethod(method); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	inClass(machine, "Surrounding.Caller", func() {
		for name, want := range map[string]string{"Part": "Boolean", "Ancestor.Part": "Integer", "Surrounding.Part": "Boolean"} {
			machine.splitStaticFieldMember(name + ".read")
			for _, call := range []ir.Expr{
				{Kind: ir.ExprCall, Callee: name + ".read"},
				{Kind: ir.ExprCall, Left: &ir.Expr{Kind: ir.ExprVariable, Name: name}, Callee: "read"},
			} {
				if got := machine.declaredType(&call, runningLocals{machine}); got != want {
					t.Errorf("argument %s.read (callee %s) = %q, want %q", name, call.Callee, got, want)
				}
				if got := machine.declaredExpressionType(call); got != want {
					t.Errorf("null branch %s.read (callee %s) = %q, want %q", name, call.Callee, got, want)
				}
			}
		}
	})
}
