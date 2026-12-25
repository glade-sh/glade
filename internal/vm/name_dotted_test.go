package vm

import (
	"strings"
	"testing"
)

// A look-up by owner and name has to find what the joined name finds, the
// first time and from memory, for names that exist, do not exist, have blanks
// around them or belong to a gated platform namespace.
func TestDottedClassLookupMatchesJoinedName(t *testing.T) {
	names := []string{"Part", "PART", "Missing", "", " Part", "Part ", "Part.Deep", strings.Repeat("Long", 40)}
	owners := []string{"FirstOwner", "firstowner", "SecondOwner", "Nobody", "", " FirstOwner", "wave", "ConnectApi"}
	split, joined := typeContextVM(t), typeContextVM(t)
	for range 3 {
		for _, owner := range owners {
			for _, name := range names {
				got, gotOK := split.lookupDottedClassRaw(owner, name)
				want, wantOK := joined.lookupClassRaw(owner + "." + name)
				if gotOK != wantOK || got.Name != want.Name {
					t.Errorf("%q and %q: found %q %v, joined %q %v", owner, name, got.Name, gotOK, want.Name, wantOK)
				}
			}
		}
	}
	if err := split.RegisterClass(Class{Name: "Nobody.Missing"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := split.lookupDottedClassRaw("Nobody", "Missing"); !ok {
		t.Error("a class registered after the miss is not found")
	}
}

func TestSplitClassMemberPathTakesTheLongestClass(t *testing.T) {
	machine := typeContextVM(t)
	for name, want := range map[string]string{
		"FirstOwner.go":           "FirstOwner|go",
		"FirstOwner.Part.go":      "FirstOwner.Part|go",
		"FirstOwner.Part.go.more": "FirstOwner.Part|go.more",
		"firstowner.missing.go":   "FirstOwner|missing.go",
		"FirstOwner.":             "FirstOwner|",
		"Nobody.go":               "",
		".go":                     "",
		"go":                      "",
		"":                        "",
	} {
		class, member, ok := machine.splitClassMember(name)
		got := class + "|" + member
		if !ok {
			got = class + member
		}
		if got != want {
			t.Errorf("%q splits into %q, want %q", name, got, want)
		}
	}
}

// The full name of a refused field is in the message, and only there.
func TestFieldAccessNamesTheFieldInItsError(t *testing.T) {
	machine := typeContextVM(t)
	inClass(machine, "SecondOwner", func() {
		field := machine.checkFieldAccess("FirstOwner", "private", "secret", nil)
		member := machine.checkMemberAccess("FirstOwner", "private", "FirstOwner.secret", nil)
		if field == nil || member == nil || field.Error() != member.Error() {
			t.Fatalf("field %v, member %v", field, member)
		}
	})
}

func TestSystemLabelNames(t *testing.T) {
	for name, want := range map[string]string{
		"Label.Hello": "Label.Hello", "label.Hello": "Label.Hello", "Label.ns.Hello": "Label.ns.Hello",
		"System.Label.Hello": "Label.Hello", "SYSTEM.LABEL.ns.Hello": "Label.ns.Hello", "sy\u017Ftem.Label.Hello": "Label.Hello",
		"Label": "", "Label.a.b.c": "", "System.debug": "", "Labels.Hello": "", "": "", "a.Label.b": "",
	} {
		if got, ok := systemLabelName(name); got != want || ok != (want != "") {
			t.Errorf("%q names label %q %v, want %q", name, got, ok, want)
		}
	}
}

func TestDottedLookupsBuildNoText(t *testing.T) {
	defer SetTypeContextVerification(false)()
	machine := typeContextVM(t)
	modifiers := []string{"static"}
	inClass(machine, "FirstOwner", func() {
		for name, ask := range map[string]func(){
			"class found":        func() { machine.lookupDottedClassRaw("FirstOwner", "Part") },
			"class missing":      func() { machine.lookupDottedClassRaw("FirstOwner", "Missing") },
			"nested missing":     func() { machine.lookupNestedTypeByOwner("FirstOwner", "Missing") },
			"class and member":   func() { machine.splitClassMember("SecondOwner.Part.run") },
			"field access":       func() { machine.checkFieldAccess("FirstOwner", "private", "secret", modifiers) },
			"enum missing":       func() { machine.resolveEnumClass("Missing") },
			"address or place":   func() { machine.addressLocationTypesMatch("FirstOwner", "SecondOwner") },
			"platform enum name": func() { namedEnumStaticValue("Schema.DisplayType", nil, "FirstOwner.Part") },
			"label name":         func() { systemLabelName("FirstOwner.Part") },
		} {
			ask()
			if n := testing.AllocsPerRun(100, ask); n != 0 {
				t.Errorf("%s: %v allocations", name, n)
			}
		}
	})
}
