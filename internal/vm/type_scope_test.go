package vm

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func typeScopeVM(t *testing.T) *VM {
	t.Helper()
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	for _, class := range []Class{
		{Name: "Shape", IsInterface: true},
		{Name: "Base", Interfaces: []string{"Shape"}, Modifiers: []string{"with sharing"}},
		{Name: "Child", SuperClass: "Base"},
		{Name: "FirstOwner"}, {Name: "FirstOwner.Part", SuperClass: "Base"},
		{Name: "SecondOwner"}, {Name: "SecondOwner.Part"},
	} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	return machine
}

// The same short name means another class in each owner, so an answer kept for
// one calling class must not reach the other.
func TestTypeScopeKeepsCallingClassesApart(t *testing.T) {
	machine := typeScopeVM(t)
	for range 3 {
		for class, fits := range map[string]bool{"FirstOwner": true, "SecondOwner": false} {
			inClass(machine, class, func() {
				if got := machine.typeMatches("Part", "Shape", nil); got != fits {
					t.Errorf("Part in %s matches Shape: %v", class, got)
				}
				if got := machine.isSubclass("Part", "Base"); got != fits {
					t.Errorf("Part in %s extends Base: %v", class, got)
				}
				if _, got := machine.typeDistance("Part", "Shape", nil); got != fits {
					t.Errorf("Part in %s leads to Shape: %v", class, got)
				}
				if got, _ := machine.resolveClassName("Part"); got != class+".Part" {
					t.Errorf("Part in %s is %q", class, got)
				}
				if got, member, _ := machine.splitClassMember("Part.run"); got != class+".Part" || member != "run" {
					t.Errorf("Part.run in %s is %q %q", class, got, member)
				}
			})
		}
	}
}

// Methods of one class share their scope. A new class ends every answer.
func TestTypeScopeFollowsTheRegistry(t *testing.T) {
	machine := typeScopeVM(t)
	ask := func(method string) (matches, extends bool) {
		inClass(machine, "FirstOwner", func() {
			machine.currentMethod.Name = method
			matches, extends = machine.typeMatches("Late", "Shape", nil), machine.typeAssignableTo("FirstOwner.Late", "Base")
		})
		return matches, extends
	}
	for _, method := range []string{"FirstOwner.run", "FirstOwner.stop"} {
		if matches, extends := ask(method); matches || extends {
			t.Fatalf("Late fits before it exists: %v %v", matches, extends)
		}
	}
	if len(machine.typeScopes) != 1 || len(machine.typeContexts) != 2 {
		t.Fatalf("%d scopes and %d contexts for two methods of one class", len(machine.typeScopes), len(machine.typeContexts))
	}
	if err := machine.RegisterClass(Class{Name: "FirstOwner.Late", SuperClass: "Base"}); err != nil {
		t.Fatal(err)
	}
	if matches, extends := ask("FirstOwner.run"); !matches || !extends {
		t.Fatalf("Late does not fit after its registration: %v %v", matches, extends)
	}
}

func TestTypeScopeVerificationFindsAWrongAnswer(t *testing.T) {
	machine := typeScopeVM(t)
	inClass(machine, "FirstOwner", func() {
		machine.isSubclass("Child", "Base")
		machine.typeContextNow.scope.relations[typeRelation{relationSubclass, "Child", "Base"}] = 0
		defer func() {
			if _, ok := recover().(verificationFault); !ok {
				t.Error("a wrong answer was not found")
			}
		}()
		machine.isSubclass("Child", "Base")
	})
}

func TestTypeScopeAnswersWithoutAllocation(t *testing.T) {
	defer SetTypeContextVerification(false)()
	machine := typeScopeVM(t)
	child, _ := machine.lookupClass("Child")
	inClass(machine, "FirstOwner", func() {
		for name, ask := range map[string]func(){
			"assignable":       func() { machine.typeAssignableTo("Child", "Shape") },
			"not assignable":   func() { machine.typeAssignableTo("Shape", "Child") },
			"matches":          func() { machine.typeMatches("Child", "Shape", nil) },
			"distance":         func() { machine.typeDistance("Child", "Shape", nil) },
			"subclass":         func() { machine.isSubclass("Child", "Base") },
			"class name":       func() { machine.resolveClassName("Part") },
			"class and member": func() { machine.splitStaticFieldMember("Part.total") },
			"super class":      func() { machine.resolvedSuperClassName(child) },
			"record type":      func() { machine.isSObjectLikeType("Child") },
			"sharing":          func() { machine.classSharingMode("Child") },
			"caller namespace": func() { machine.currentCallerNamespace() },
		} {
			ask()
			if n := testing.AllocsPerRun(100, ask); n != 0 {
				t.Errorf("%s: %v allocations", name, n)
			}
		}
	})
}

// A field is found where it was found before, also after the first write has
// given the class a map of its own, and a missing one is searched again once
// a class gains it.
func TestFieldHolderIsRemembered(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	for _, class := range []Class{
		{Name: "Root", Fields: map[string]Field{"size": {Name: "size", Type: "Integer"}}, StaticFields: map[string]Field{"total": {Name: "total", Type: "Integer", Static: true, InitialValue: Int(1)}}},
		{Name: "Middle", SuperClass: "Root"},
		{Name: "Leaf", SuperClass: "Middle"},
		{Name: "Leaf.Inner"},
	} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	inClass(machine, "Leaf", func() {
		for want := int64(1); want < 4; want++ {
			field, owner, ok := machine.lookupStaticField("Leaf.Inner", "TOTAL")
			if !ok || owner != "Root" || field.Value.Int != want {
				t.Fatalf("total is %d of %q, %v; want %d of Root", field.Value.Int, owner, ok, want)
			}
			class, _ := machine.lookupClass(owner)
			machine.writeStaticFieldValue(owner, "total", class, field, Int(want+1))
			if field, owner, ok := machine.lookupField("Leaf", "Size"); !ok || owner != "Root" || field.Name != "size" {
				t.Fatalf("size is %q of %q, %v", field.Name, owner, ok)
			}
			if _, _, ok := machine.lookupStaticField("Leaf", "late"); ok {
				t.Fatal("late exists")
			}
		}
		class, _ := machine.lookupClass("Middle")
		machine.writeStaticFieldValue("Middle", "late", class, Field{Name: "late", Type: "Integer", Static: true}, Int(9))
		if field, owner, ok := machine.lookupStaticField("Leaf", "late"); !ok || owner != "Middle" || field.Value.Int != 9 {
			t.Fatalf("late is %d of %q, %v after it was written", field.Value.Int, owner, ok)
		}
	})
}

func TestFieldSearchAsksOneClass(t *testing.T) {
	defer SetTypeContextVerification(false)()
	machine := typeScopeVM(t)
	inClass(machine, "FirstOwner", func() {
		if err := machine.ensureClassInitialized("FirstOwner"); err != nil {
			t.Fatal(err)
		}
		for name, ask := range map[string]func(){
			"missing static field":   func() { machine.lookupStaticField("FirstOwner.Part", "missing") },
			"missing instance field": func() { machine.lookupField("FirstOwner.Part", "missing") },
			"initialized class":      func() { machine.ensureClassInitialized("FirstOwner") },
		} {
			ask()
			before := machine.classLookupNameStats.Hits
			if n := testing.AllocsPerRun(100, ask); n != 0 {
				t.Errorf("%s: %v allocations", name, n)
			}
			if asked := machine.classLookupNameStats.Hits - before; asked != 0 {
				t.Errorf("%s: %d class look-ups in 101 questions", name, asked)
			}
		}
	})
}

// Made-up names must not fill the memory of a long run.
func TestTypeScopeStaysBounded(t *testing.T) {
	defer SetTypeContextVerification(false)()
	machine := typeScopeVM(t)
	inClass(machine, "FirstOwner", func() {
		for i := range maxAccessMemoEntries + 100 {
			machine.resolveClassName("Made" + strconv.Itoa(i))
		}
		if n := len(machine.typeContextNow.scope.classNames); n > maxAccessMemoEntries {
			t.Fatalf("%d answers are kept", n)
		}
		if name, ok := machine.resolveClassName("Part"); !ok || name != "FirstOwner.Part" {
			t.Fatalf("Part is %q after many other names", name)
		}
	})
}

// A field that a subclass declares again keeps a slot of its own, for each
// receiver type.
func TestInstanceFieldSlotPerReceiver(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	size := func() map[string]Field { return map[string]Field{"size": {Name: "size", Type: "Integer"}} }
	for _, class := range []Class{
		{Name: "Root", Fields: size()}, {Name: "Same", SuperClass: "Root", Fields: size()}, {Name: "Other", SuperClass: "Root"},
	} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	field := Field{Name: "size", Type: "Integer"}
	inClass(machine, "Root", func() {
		for range 2 {
			if got, want := machine.instanceFieldStorageName("Same", "Root", field), inheritedInstanceFieldStoragePrefix+"Root:size"; got != want {
				t.Errorf("Root's size in Same is at %q, want %q", got, want)
			}
			if got := machine.instanceFieldStorageName("Other", "Root", field); got != "size" {
				t.Errorf("Root's size in Other is at %q", got)
			}
		}
	})
}

// A path split while looking for a field cannot decide a later method call.
// NATIVE internal/apextest/testdata/conformance/static_member_subclass_qualifier/org.tsv:10-13
func TestNestedCallAfterFieldLookup(t *testing.T) {
	machine := overloadMachine(t, `
class Container
class Container.Part
class Parent
class Parent.Part
class Container.Caller : Parent
`)
	inClass(machine, "Container.Caller", func() {
		for range 2 {
			machine.splitStaticFieldMember("Part.run")
			if owner, member, ok := machine.splitClassMember("Part.run"); !ok || owner != "Container.Part" || member != "run" {
				t.Fatalf("Part.run resolved to %q.%q", owner, member)
			}
		}
	})
}
