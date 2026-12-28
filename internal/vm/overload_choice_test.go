package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/overload"
)

// overloadMachine registers classes from lines such as
// "Sub : Base" and "Sub.told(Object)", with modifiers in front.
func overloadMachine(t *testing.T, lines string) *VM {
	t.Helper()
	machine := New(nil)
	constructors := map[string][]Method{}
	var classes []Class
	for _, line := range strings.Split(strings.TrimSpace(lines), "\n") {
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		last := words[len(words)-1]
		if words[0] == "class" || words[0] == "interface" {
			class := Class{Name: words[1], IsInterface: words[0] == "interface", Nested: strings.Contains(words[1], ".")}
			if len(words) == 4 && words[2] == ":" {
				class.SuperClass = words[3]
			}
			if len(words) == 4 && words[2] == "::" {
				class.Interfaces = []string{words[3]}
			}
			classes = append(classes, class)
			continue
		}
		name, params, _ := strings.Cut(strings.TrimSuffix(last, ")"), "(")
		method := Method{Name: name, ClassName: name[:strings.LastIndexByte(name, '.')], ReturnType: "String", APIVersion: "67.0"}
		for _, param := range strings.Split(params, ";") {
			if param != "" {
				method.Params = append(method.Params, Param{Name: "p", Type: param})
			}
		}
		for _, word := range words[:len(words)-1] {
			switch word {
			case "static":
				method.IsStatic = true
			case "private":
				method.Access = word
			case "abstract":
				method.Modifiers = append(method.Modifiers, word)
			case "new":
				method.IsConstructor = true
			}
		}
		if method.IsConstructor {
			constructors[method.ClassName] = append(constructors[method.ClassName], method)
			continue
		}
		if err := machine.RegisterMethod(method); err != nil {
			t.Fatal(err)
		}
	}
	for _, class := range classes {
		class.Constructors = constructors[class.Name]
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	return machine
}

const overloadFamily = `
interface OvFace
interface OvWide
interface OvNarrow :: OvWide
class OvBase
class OvSub : OvBase
class OvOther :: OvFace
class OvOuter
class OvOuter.Part
class OvPrivate
class OvOpen : OvPrivate
class OvStaticBase
class OvStaticSub : OvStaticBase
OvBase.told(Object)
OvBase.told(String)
OvSub.told(Object)
OvFace.told(Object)
OvOther.told(Object)
OvOther.told(String)
OvWide.told(Object)
OvNarrow.told(String)
private OvPrivate.told(String)
OvOpen.told(Object)
static OvStaticBase.go(String)
static OvStaticSub.go(Object)
static OvStaticSub.only(OvSub)
static OvStaticBase.only(Object)
OvOuter.Part.go(OvSub)
OvOuter.Part.text(Object)
static OvOuter.go(Object)
static OvOuter.text(String)
OvOuter.own(Object)
new OvSub.OvSub(Integer;Object)
new OvSub.OvSub(Integer;List<Account>)
static OvOuter.rows(List<SObject>)
static OvOuter.rows(List<Account>)
static OvOuter.narrow(Object)
static OvOuter.narrow(Account)
static OvOuter.narrow(List<Account>)
static OvOuter.narrow(Map<Id,Account>)
static OvOuter.keyed(Map<Id,Object>)
static OvOuter.keyed(Map<String,Object>)
static OvOuter.texts(Set<String>)
static OvOuter.texts(Object)
static OvOuter.view(OvBase)
static OvOuter.view(OvSub)
static OvOuter.number(Decimal)
static OvOuter.number(Long)
static OvOuter.id(Id)
static OvOuter.id(Object)
static OvOuter.one(String)
`

func TestChooseOverload(t *testing.T) {
	machine := overloadMachine(t, overloadFamily)
	for _, test := range []struct {
		kind overload.Kind
		call string // Type.name
		args string
		want string // the outcome, or Class(params) of the declaration
	}{
		{overload.Instance, "OvSub.told", "String", "OvBase(String)"},
		{overload.Instance, "OvSub.told", "Object", "OvSub(Object)"},
		{overload.Instance, "OvBase.told", "Object", "OvBase(Object)"},
		{overload.Instance, "OvSub.told", "null", "ambiguous"},
		{overload.Instance, "OvSub.told", "?", "unknown"},
		{overload.Instance, "OvSub.missing", "String", "none"},
		{overload.Instance, "OvFace.told", "String", "OvFace(Object)"},
		{overload.Instance, "OvOther.told", "String", "OvOther(String)"},
		{overload.Instance, "OvNarrow.told", "Object", "OvWide(Object)"},
		{overload.Instance, "OvNarrow.told", "String", "OvNarrow(String)"},
		{overload.Instance, "OvOpen.told", "Object", "OvOpen(Object)"},
		{overload.Instance, "OvOpen.told", "String", "not visible OvPrivate(String)"},
		{overload.Static, "OvStaticSub.go", "String", "OvStaticSub(Object)"},
		{overload.Static, "OvStaticSub.only", "Object", "OvStaticBase(Object)"},
		{overload.Static, "OvStaticSub.only", "OvSub", "OvStaticSub(OvSub)"},
		{overload.Static, "OvStaticSub.go", "null", "OvStaticSub(Object)"},
		{overload.Static, "OvOuter.own", "Object", "none"},
		{overload.Static, "OvOuter.rows", "List<SObject>", "OvOuter(List<SObject>)"},
		{overload.Static, "OvOuter.rows", "List<Account>", "OvOuter(List<Account>)"},
		{overload.Static, "OvOuter.rows", "List<Contact>", "OvOuter(List<SObject>)"},
		{overload.Static, "OvOuter.narrow", "SObject", "OvOuter(Object)"},
		{overload.Static, "OvOuter.narrow", "List<SObject>", "OvOuter(List<Account>)"},
		{overload.Static, "OvOuter.narrow", "Map<Id,SObject>", "OvOuter(Object)"},
		{overload.Static, "OvOuter.narrow", "List<AggregateResult>", "OvOuter(Object)"},
		{overload.Static, "OvOuter.narrow", "Account", "OvOuter(Account)"},
		{overload.Static, "OvOuter.keyed", "Map<Id,String>", "OvOuter(Map<Id,Object>)"},
		{overload.Static, "OvOuter.texts", "Set<Id>", "OvOuter(Object)"},
		{overload.Static, "OvOuter.view", "OvSub", "OvOuter(OvSub)"},
		{overload.Static, "OvOuter.view", "OvBase", "OvOuter(OvBase)"},
		{overload.Static, "OvOuter.number", "Integer", "OvOuter(Long)"},
		{overload.Static, "OvOuter.id", "String", "OvOuter(Id)"},
		{overload.Static, "OvOuter.one", "?", "OvOuter(String)"},
		{overload.Static, "OvOuter.one", "null", "OvOuter(String)"},
		{overload.Constructor, "OvSub.new", "Integer;List<Account>", "OvSub(Integer;List<Account>)"},
		{overload.Constructor, "OvSub.new", "Integer;Object", "OvSub(Integer;Object)"},
		{overload.Plain, "OvOuter.Part.go", "OvSub", "OvOuter.Part(OvSub)"},
		{overload.Plain, "OvOuter.Part.go", "Object", "OvOuter(Object) enclosing"},
		{overload.Plain, "OvOuter.Part.text", "String", "OvOuter.Part(Object)"},
		{overload.Plain, "OvOuter.Part.own", "Object", "none"},
	} {
		dot := strings.LastIndexByte(test.call, '.')
		call := overloadCall{Kind: test.kind, Type: test.call[:dot], Name: test.call[dot+1:]}
		for _, arg := range strings.Split(test.args, ";") {
			call.Args = append(call.Args, strings.Trim(arg, "?"))
		}
		choice := machine.chooseOverload(call)
		got := choice.Outcome.String()
		if choice.Method != nil {
			got = strings.TrimPrefix(got+" ", "chosen ") + overloadText(choice.Method)
			if choice.Enclosing {
				got += " enclosing"
			}
		}
		if got != test.want {
			t.Errorf("%s(%s): %s, want %s", test.call, test.args, got, test.want)
		}
		if again := machine.chooseOverload(call); again != choice {
			t.Errorf("%s(%s): a second question has another answer", test.call, test.args)
		}
	}
}

func overloadText(method *Method) string {
	params := make([]string, len(method.Params))
	for i, param := range method.Params {
		params[i] = param.Type
	}
	return method.ClassName + "(" + strings.Join(params, ";") + ")"
}

func TestOverrideFor(t *testing.T) {
	machine := overloadMachine(t, overloadFamily)
	declaration := func(typeName, arg string) *Method {
		return machine.chooseOverload(overloadCall{Kind: overload.Instance, Type: typeName, Name: "told", Args: []string{arg}}).Method
	}
	for _, test := range []struct{ typeName, arg, object, want string }{
		{"OvBase", "Object", "OvSub", "OvSub(Object)"},
		{"OvBase", "String", "OvSub", "OvBase(String)"},
		{"OvBase", "Object", "OvBase", "OvBase(Object)"},
		{"OvFace", "String", "OvOther", "OvOther(Object)"},
		{"OvPrivate", "String", "OvOpen", "OvPrivate(String)"},
	} {
		if got := overloadText(machine.overrideFor(declaration(test.typeName, test.arg), test.object)); got != test.want {
			t.Errorf("%s.told(%s) for a %s: %s, want %s", test.typeName, test.arg, test.object, got, test.want)
		}
	}
}

// The same machine can run callers at different API versions.
// NATIVE internal/apextest/testdata/conformance/argument_and_receiver_views/org.tsv:10-17
func TestIterableChoiceFollowsCallerVersion(t *testing.T) {
	machine := overloadMachine(t, `
class Choices
static Choices.pick(Iterable<String>)
static Choices.pick(Object)
`)
	for _, test := range []struct{ api, argument, want string }{
		{"57.0", "Set<Id>", "Object"},
		{"58.0", "Set<Id>", "Iterable<String>"},
		{"60.0", "List<Id>", "Iterable<String>"},
		{"59.0", "List<Id>", "Object"},
		{"57.0", "Set<Id>", "Object"},
		{"50.0", "List<String>", "Iterable<String>"},
	} {
		machine.currentMethod.APIVersion = test.api
		machine.typeContextNow = nil
		got := machine.chooseOverload(overloadCall{Kind: overload.Static, Type: "Choices", Name: "pick", Args: []string{test.argument}})
		if got.Outcome != overload.Chosen || got.Method.Params[0].Type != test.want {
			t.Errorf("pick(%s) at %s chose %v, want %s", test.argument, test.api, got, test.want)
		}
	}
}
