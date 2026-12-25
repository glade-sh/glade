package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// heapOfNames runs Apex that turns names into texts and reads the heap after
// each, as code of a class or as anonymous code when class is empty. asked lets
// other code ask for the same names first.
func heapOfNames(t *testing.T, class string, kept, asked bool) map[string]string {
	t.Helper()
	previous := typeContextOff
	typeContextOff = !kept
	defer func() { typeContextOff = previous }()
	program, err := CompileAnonymous(`
List<String> held = new List<String>();
Integer h0 = Limits.getHeapSize();
held.add(Account.class.getName());
Integer h1 = Limits.getHeapSize();
held.add(Account.class.getName());
Integer h2 = Limits.getHeapSize();
held.add(Alpha.class.getName());
held.add(Alpha.class.getName());
Integer h3 = Limits.getHeapSize();
held.add(List<Alpha>.class.getName());
held.add(List<Alpha>.class.getName());
Integer h4 = Limits.getHeapSize();
for (Integer i = 0; i < 3; i++) {
	held.add(List<Alpha>.class.getName());
	held.add(Contact.class.getName());
}
Integer h5 = Limits.getHeapSize();
String first = 'Opportu' + 'nity', second = 'Opportunit' + 'y';
held.add(Type.forName(first).getName());
held.add(Type.forName(second).getName());
Integer h6 = Limits.getHeapSize();
held.add(Schema.Account.class.getName());
held.add(Schema.Account.class.getName());
Integer h7 = Limits.getHeapSize();
held.add(Alpha.Beta.class.getName());
held.add(Alpha.Beta.class.getName());
Integer h8 = Limits.getHeapSize();
held.add(Color.RED.name());
held.add(Color.RED.name());
Integer h9 = Limits.getHeapSize();
held.add(new AlphaException('a').getTypeName());
held.add(new AlphaException('b').getTypeName());
Integer h10 = Limits.getHeapSize();
held.add(List<Beta>.class.getName());
held.add(List<Beta>.class.getName());
Integer h11 = Limits.getHeapSize();
held.add(Map<String,List<Beta>>.class.getName());
held.add(Map<String,List<Beta>>.class.getName());
Integer h12 = Limits.getHeapSize();
held.add(Beta.class.getName());
held.add(Beta.class.getName());
Integer h13 = Limits.getHeapSize();`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	for _, class := range []Class{{Name: "Alpha"}, {Name: "Alpha.Beta", Nested: true}, {Name: "Color", EnumValues: []string{"RED"}}, {Name: "AlphaException", SuperClass: "Exception"}} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	figures := map[string]string{}
	run := func() {
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		if kept && len(machine.typeContexts) == 0 {
			t.Fatal("no answer was kept")
		}
		for name, value := range machine.Globals {
			if strings.HasPrefix(name, "h") && value.Kind == ValueInt {
				figures[name] = value.String()
			}
		}
	}
	ask := func() {
		for _, name := range []string{"Account", "Contact", "Opportunity", "Alpha", "List<Alpha>", "Schema.Account", "Alpha.Beta", "Color", "AlphaException", "List<Beta>", "Map<String,List<Beta>>", "Beta"} {
			machine.resolveClassName(strings.Clone(name))
			machine.splitClassMember(name + ".RED")
			machine.resolveTypeNameInClass(class, strings.Clone(name))
		}
	}
	steps := func() {
		if asked {
			ask()
		}
		run()
	}
	if class == "" {
		steps()
	} else {
		inClass(machine, class, steps)
	}
	return figures
}

// The heap model counts a text once per address, so a kept name must be the
// copy a fresh answer would be: the same figure whether names are kept, and
// whoever asked first.
func TestKeptNamesDoNotMoveTheHeapFigure(t *testing.T) {
	defer SetTypeContextVerification(false)()
	for _, class := range []string{"", "Alpha"} {
		want := heapOfNames(t, class, false, false)
		if len(want) != 14 {
			t.Fatalf("%d readings: %v", len(want), want)
		}
		for _, asked := range []bool{false, true} {
			got := heapOfNames(t, class, true, asked)
			for name, figure := range want {
				if got[name] != figure {
					t.Errorf("in class %q, asked before %v: %s is %s with kept names, %s without", class, asked, name, got[name], figure)
				}
			}
		}
		t.Logf("in class %q: %v", class, want)
	}
}

func TestKeptNameHasTheBytesOfTheAsker(t *testing.T) {
	for _, tc := range []struct {
		question, name string
		itself         bool
	}{{"Account", "Account", true}, {" Account ", "Account", true}, {" Account ", " Account ", true}, {"account", "Account", false}, {"", "", true}, {"  ", "", true}} {
		kept := itselfOr(tc.question, tc.name, tc.itself, true)
		other := strings.Clone(tc.question)
		got := kept.of(other)
		if got != tc.name {
			t.Errorf("%q gets %q, want %q", tc.question, got, tc.name)
		}
		if inside := tc.name != "" && strings.Contains(other, got) && heapStringKeyOf(got).ptr-heapStringKeyOf(other).ptr < uintptr(len(other)); tc.name != "" && inside != tc.itself {
			t.Errorf("%q: the answer is a part of the asker's text: %v", tc.question, inside)
		}
	}
}
