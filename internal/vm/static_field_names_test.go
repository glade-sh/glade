package vm

import (
	"fmt"
	"sync"
	"testing"
)

func init() { verifyStaticFieldNames = true }

func staticNamesClass(name string, statics ...string) Class {
	class := Class{Name: name, Namespace: "acme", StaticFields: map[string]Field{}}
	for _, field := range statics {
		class.StaticFields[field] = Field{Name: field, Type: "String", Static: true, Value: String(name + "." + field)}
	}
	return class
}

func staticNamesMachine(t testing.TB, classes ...Class) *VM {
	t.Helper()
	machine := New(nil)
	for _, class := range classes {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	return machine
}

func staticNamesOwner(machine *VM, namespace, name string) string {
	_, owner, ok := machine.lookupNamespaceStaticField(namespace, name)
	if !ok {
		return ""
	}
	return owner
}

func TestStaticFieldNamesFollowTheClassTable(t *testing.T) {
	alias := staticNamesClass("Renamed")
	alias.StaticFields["slot"] = Field{Name: "shownName", Type: "String", Static: true}
	base := staticNamesMachine(t, staticNamesClass("Settings", "Limits_x", "endpoint"), staticNamesClass("Empty"), alias)
	for _, stage := range []string{"open", "frozen"} {
		if stage == "frozen" {
			base.FreezeClassLookup()
		}
		for name, want := range map[string]string{"endpoint": "Settings", "ENDPOINT": "Settings", " limits_X ": "Settings", "slot": "Renamed", "shownname": "Renamed", "missing": "", "": ""} {
			if got := staticNamesOwner(base, "ACME", name); got != want {
				t.Errorf("%s: %q belongs to %q, want %q", stage, name, got, want)
			}
		}
		if got := staticNamesOwner(base, "other", "endpoint"); got != "" {
			t.Errorf("%s: another namespace finds %q", stage, got)
		}
	}
	first, second := base.CloneRuntimeFrozenShared(nil), base.CloneRuntimeFrozenShared(nil)
	if err := first.RegisterClass(staticNamesClass("Late", "arrivedLater")); err != nil {
		t.Fatal(err)
	}
	if got := staticNamesOwner(first, "acme", "arrivedlater"); got != "Late" {
		t.Errorf("a class registered on a clone is found as %q", got)
	}
	third := first.CloneRuntimeFrozenShared(nil)
	if got := staticNamesOwner(third, "acme", "arrivedLater"); got != "Late" {
		t.Errorf("a clone of that clone finds %q", got)
	}
	for name, machine := range map[string]*VM{"sibling": second, "base": base} {
		if got := staticNamesOwner(machine, "acme", "arrivedLater"); got != "" {
			t.Errorf("the %s finds %q in a class it does not have", name, got)
		}
	}
	// A write under a name the class did not hold adds a field.
	class, ok := second.ensureMutableClass("Empty")
	if !ok {
		t.Fatal("no class Empty")
	}
	second.writeStaticFieldValue("Empty", "fresh", class, Field{Name: "fresh", Type: "String", Static: true}, String("x"))
	if got := staticNamesOwner(second, "acme", "fresh"); got != "Empty" {
		t.Errorf("a field added by a write is found as %q", got)
	}
}

func TestStaticFieldNamesAreSharedByClones(t *testing.T) {
	var classes []Class
	for i := range 40 {
		classes = append(classes, staticNamesClass(fmt.Sprintf("Class%d", i), fmt.Sprintf("field%d", i)))
	}
	base := staticNamesMachine(t, classes...)
	base.FreezeClassLookup()
	clones := make([]*VM, 8)
	for i := range clones {
		clones[i] = base.CloneRuntimeFrozenShared(nil)
	}
	var wait sync.WaitGroup
	for _, clone := range clones {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for i := range 40 {
				if got, want := staticNamesOwner(clone, "acme", fmt.Sprintf("FIELD%d", i)), fmt.Sprintf("Class%d", i); got != want {
					t.Errorf("field%d belongs to %q, want %q", i, got, want)
				}
			}
			if !clone.lacksNamespaceStaticField("acme", "nowhere") {
				t.Error("an unknown name needs a search")
			}
		}()
	}
	wait.Wait()
	if base.frozenClassLookup.staticNames.Load() == nil {
		t.Fatal("the clones did not share their set")
	}
}

func BenchmarkUnknownNamespaceStaticField(b *testing.B) {
	verifyStaticFieldNames = false
	defer func() { verifyStaticFieldNames = true }()
	var classes []Class
	for i := range 2000 {
		classes = append(classes, staticNamesClass(fmt.Sprintf("Class%d", i), "first", "second"))
	}
	machine := staticNamesMachine(b, classes...)
	machine.FreezeClassLookup()
	b.ReportAllocs()
	for b.Loop() {
		if _, _, ok := machine.lookupNamespaceStaticField("acme", "serviceLayer"); ok {
			b.Fatal("found")
		}
	}
}
