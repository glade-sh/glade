package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func lexicalVM(t *testing.T) *VM {
	t.Helper()
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	method := func(name string, static bool, types ...string) Method {
		m := Method{Name: name, IsStatic: static, Access: "public"}
		for i, typ := range types {
			m.Params = append(m.Params, Param{Name: string(rune('a' + i)), Type: typ})
		}
		return m
	}
	for _, class := range []Class{
		{Name: "Base", Methods: map[string]Method{
			"scale": method("Base.scale", false, "Integer"),
			"make":  method("Base.make", true, "String"),
		}},
		{Name: "Leaf", SuperClass: "Base", Methods: map[string]Method{
			"scale":  method("Leaf.scale", false, "Integer"),
			"helper": method("Leaf.helper", true, "Integer"),
		}},
		{Name: "Loop", SuperClass: "Pool"}, {Name: "Pool", SuperClass: "Loop"},
	} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	return machine
}

func TestLexicalMemberComesFromTheNearestClass(t *testing.T) {
	machine := lexicalVM(t)
	inClass(machine, "Leaf", func() {
		for range 2 {
			for _, tc := range []struct {
				owner, member string
				arg           Value
				instance      bool
				want          string
			}{
				{"Leaf", "scale", Int(1), true, "Leaf.scale"},
				{"leaf", "SCALE", Int(1), true, "Leaf.scale"},
				{"Leaf", "scale", Int(1), false, ""},
				{"Leaf", "make", String("x"), false, "Base.make"},
				{"Leaf", "helper", Int(1), false, "Leaf.helper"},
				{"Leaf", "helper", String("x"), false, ""},
				{"Loop", "helper", Int(1), true, ""},
				{"Nobody", "helper", Int(1), true, ""},
			} {
				got, ok, ambiguous := machine.resolveLexicalMember(tc.owner, tc.member, []Value{tc.arg}, tc.instance, false)
				if got.Name != tc.want || ok != (tc.want != "") || ambiguous {
					t.Errorf("%s.%s = %q %v %v, want %q", tc.owner, tc.member, got.Name, ok, ambiguous, tc.want)
				}
			}
			surface := machine.MethodOverloads["Base.scale"][0]
			if got := machine.resolveLexicalOverride(surface, "Leaf", "scale"); got.Name != "Leaf.scale" {
				t.Errorf("override of Base.scale is %q", got.Name)
			}
		}
	})
}

// A method registered later is one more candidate at once.
func TestLexicalMemberFollowsMethodRegistration(t *testing.T) {
	machine := lexicalVM(t)
	inClass(machine, "Leaf", func() {
		find := func() bool {
			_, ok, _ := machine.resolveLexicalMember("Leaf", "helper", []Value{String("x")}, false, false)
			return ok
		}
		if find() {
			t.Fatal("helper takes a String")
		}
		if err := machine.RegisterMethod(Method{Name: "Leaf.helper", ClassName: "Leaf", IsStatic: true, Params: []Param{{Name: "a", Type: "String"}}}); err != nil {
			t.Fatal(err)
		}
		if !find() {
			t.Fatal("the registered method is not found")
		}
	})
}

func TestLexicalMemberIsChosenWithoutAllocation(t *testing.T) {
	defer SetTypeContextVerification(false)()
	machine := lexicalVM(t)
	number, text := []Value{Int(1)}, []Value{String("x")}
	surface := machine.MethodOverloads["Base.scale"][0]
	inClass(machine, "Leaf", func() {
		for name, ask := range map[string]func(){
			"own method":       func() { machine.resolveLexicalMember("Leaf", "helper", number, false, false) },
			"inherited method": func() { machine.resolveLexicalMember("Leaf", "make", text, true, false) },
			"no such method":   func() { machine.resolveLexicalMember("Leaf", "missing", number, true, false) },
			"override":         func() { machine.resolveLexicalOverride(surface, "Leaf", "scale") },
		} {
			ask()
			if n := testing.AllocsPerRun(100, ask); n != 0 {
				t.Errorf("%s: %v allocations", name, n)
			}
		}
	})
}
