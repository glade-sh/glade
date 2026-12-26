package vm

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func typeContextVM(t *testing.T) *VM {
	t.Helper()
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	for _, class := range []Class{
		{Name: "FirstOwner"}, {Name: "FirstOwner.Part"},
		{Name: "SecondOwner"}, {Name: "SecondOwner.Part"},
		{Name: "Part"},
	} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	return machine
}

func inClass(machine *VM, class string, run func()) {
	previousClass, previousMethod, previousContext := machine.currentClass, machine.currentMethod, machine.typeContextNow
	machine.currentClass, machine.currentMethod, machine.typeContextNow = class, Method{Name: class + ".run", ClassName: class, APIVersion: "67.0"}, nil
	defer func() {
		machine.currentClass, machine.currentMethod, machine.typeContextNow = previousClass, previousMethod, previousContext
	}()
	run()
}

func TestTypeContextKeepsClassesApart(t *testing.T) {
	machine := typeContextVM(t)
	for range 3 { // The second and third pass answer from the context.
		for class, want := range map[string]string{"FirstOwner": "FirstOwner.Part", "SecondOwner": "SecondOwner.Part"} {
			inClass(machine, class, func() {
				if machine.typeContextHere() == nil {
					t.Fatal("no type context")
				}
				if got := machine.resolveTypeNameInClass(class, "Part"); got != want {
					t.Fatalf("Part in %s = %q, want %q", class, got, want)
				}
				if got := machine.resolveAssignableTargetType("List<Part>"); got != "List<"+want+">" {
					t.Fatalf("List<Part> in %s = %q", class, got)
				}
			})
		}
	}
}

func TestTypeContextFollowsTheRegistry(t *testing.T) {
	machine := typeContextVM(t)
	inClass(machine, "FirstOwner", func() {
		if got := machine.resolveTypeNameInClass("FirstOwner", "Late"); got != "Late" {
			t.Fatalf("Late = %q before it exists", got)
		}
		held := machine.typeContextNow
		if err := machine.RegisterClass(Class{Name: "FirstOwner.Late"}); err != nil {
			t.Fatal(err)
		}
		// A caller that suspended with the old context gets it back on return.
		machine.typeContextNow = held
		if got := machine.resolveTypeNameInClass("FirstOwner", "Late"); got != "FirstOwner.Late" {
			t.Fatalf("Late = %q after its registration", got)
		}
	})
}

func TestTypeContextRemembersNoRefusedAccess(t *testing.T) {
	machine := typeContextVM(t)
	check := func(class string) error {
		var err error
		inClass(machine, class, func() {
			for range 2 {
				err = machine.checkMemberAccess("FirstOwner", "private", "FirstOwner.secret", nil)
			}
		})
		return err
	}
	for range 2 {
		if err := check("FirstOwner"); err != nil {
			t.Fatalf("own private member: %v", err)
		}
		if err := check("SecondOwner"); err == nil || !strings.Contains(err.Error(), "not visible") {
			t.Fatalf("private member of another class: %v", err)
		}
	}
}

// storesUnchanged is a shortcut in front of coerceToDeclared. Whatever it
// lets through has to come out of the long way unchanged.
func TestStoredUnchangedMatchesCoercion(t *testing.T) {
	machine := typeContextVM(t)
	list := List(Int(1))
	list.Type = "List<Integer>"
	set := Set(String("a"))
	set.Type = "Set<String>"
	entries := Map()
	entries.Type = "Map<String,Integer>"
	part := Object("FirstOwner.Part")
	part.classInstance = true
	id := String("001000000000001AAA")
	id.Type = "Id"
	// Built with a spelling that coercion rewrites, as their constructors do.
	tokens := Set()
	tokens.Type = "Set<System.Type>"
	byName := Map()
	byName.Type = "Map<String,System.Type>"
	rows := Map()
	rows.Type = "Map<String,Integer[]>"
	values := []Value{Null, Int(7), longIntValue(7), Decimal(1.5), decimalAsDouble(Decimal(2)), Bool(true), String("text"), id, list, set, entries, part, typedNull("String"), tokens, byName, rows}
	types := []string{"Integer", "integer", "Long", "Decimal", "Double", "Boolean", "String", "STRING", "Id", "Date", "Object", "List<Integer>", "list<integer>",
		"List<Object>", "Set<String>", "Map<String,Integer>", "Map<String,Object>", "FirstOwner.Part", "Part", "SObject",
		"Set<System.Type>", "Map<String,System.Type>", "Map<String,Integer[]>"}
	var let []string
	inClass(machine, "FirstOwner", func() {
		for _, typ := range types {
			for _, value := range values {
				if machine.storesUnchanged(typ, &value) {
					let = append(let, typ)
					machine.verifyStoredUnchanged(typ, value)
				}
			}
		}
	})
	const want = "Integer integer Long Boolean String STRING List<Integer> Set<String> Map<String,Integer> FirstOwner.Part"
	if got := strings.Join(let, " "); got != want {
		t.Fatalf("types that took the shortcut:\n%s\nwant\n%s", got, want)
	}
}

// The package tests check every store against the long way. Here the long way
// has a fault: it changes an element, in place or in contents of its own.
func TestStoreCheckFindsAChangedElement(t *testing.T) {
	type longWay = func(string, Value, bool) (Value, error)
	inPlace := func(at int) longWay {
		return func(_ string, value Value, _ bool) (Value, error) {
			switch value.Kind {
			case ValueList:
				value.Coll.GetList()[at] = String("changed")
			case ValueSet:
				value.Coll.GetSet()[at] = String("changed")
			default:
				value.Coll.GetMap()[value.Coll.GetMapOrder()[at]] = String("changed")
			}
			return value, nil
		}
	}
	elsewhere := func(at int) longWay {
		return func(typ string, value Value, literal bool) (Value, error) {
			value.SetList(slices.Clone(value.Coll.GetList()))
			value.SetSet(slices.Clone(value.Coll.GetSet()))
			value.SetMap(maps.Clone(value.Coll.GetMap()))
			return inPlace(at)(typ, value, literal)
		}
	}
	unchanged := func(_ string, value Value, _ bool) (Value, error) { return value, nil }
	finds := func(machine *VM, way longWay, value Value) (found bool) {
		defer func() { _, found = recover().(verificationFault) }()
		machine.verifyStoredUnchangedBy(way, value.Type, value)
		return false
	}
	put := func(value *Value, at int) {
		key := strconv.Itoa(at)
		switch {
		case value.Kind == ValueMap:
			if _, known := value.Coll.GetMap()[key]; !known {
				value.SetMapOrder(append(value.Coll.GetMapOrder(), key))
			}
			value.Coll.GetMap()[key], value.Coll.GetMapKeys()[key] = Int(int64(at)), String(key)
		case value.Kind == ValueList && at < len(value.Coll.GetList()):
			value.Coll.GetList()[at] = Int(int64(at))
		case value.Kind == ValueList:
			value.SetList(append(value.Coll.GetList(), Int(int64(at))))
		case at < len(value.Coll.GetSet()):
			value.Coll.GetSet()[at] = Int(int64(at))
		default:
			value.SetSet(append(value.Coll.GetSet(), Int(int64(at))))
		}
	}
	for _, empty := range []func() Value{func() Value { return List() }, func() Value { return Set() }, Map} {
		for _, size := range []int{1, 256, 257, 10000} {
			filled := func() Value {
				value := empty()
				for at := range size {
					put(&value, at)
				}
				return value
			}
			// A collection that is stored once, after others were stored.
			machine := New(nil)
			for _, at := range []int{0, size / 2, size - 1} {
				value := filled()
				if !finds(machine, inPlace(at), value) || !finds(machine, elsewhere(at), filled()) {
					t.Errorf("%s of %d: element %d is not found at the first store", value.Kind, size, at)
				}
			}
			// A loop stores it at every element. What it adds is found at once,
			// a change of the first element after a while.
			value, next := filled(), size
			for range 3 {
				finds(machine, unchanged, value)
				put(&value, next)
				next++
			}
			if !finds(machine, inPlace(next-1), value) {
				t.Errorf("%s of %d: the added element is not found", value.Kind, size)
			}
			value, next = filled(), size
			finds(machine, unchanged, value)
			for !finds(machine, inPlace(0), value) && next < 2*size {
				put(&value, 0)
				put(&value, next)
				next++
			}
			if stores := next - size; stores > size/16 {
				t.Errorf("%s of %d: the first element is found after %d stores", value.Kind, size, stores)
			}
		}
	}
}

// A NaN is not equal to itself. A collection that holds one is unchanged all the
// same when the long way leaves it alone, and a changed element beside it is found.
func TestStoreCheckTakesANaNForUnchanged(t *testing.T) {
	nan := decimalAsDouble(Decimal(math.NaN()))
	entries := func(second Value) Value {
		value := Map()
		value.Type = "Map<String,Object>"
		value.SetMapOrder([]string{"v", "w"})
		value.SetMap(map[string]Value{"v": nan, "w": second})
		value.SetMapKeys(map[string]Value{"v": String("v"), "w": String("w")})
		return value
	}
	list := func(second Value) Value { return List(nan, second) }
	set := func(second Value) Value { return Set(nan, second) }
	stops := func(way func(string, Value, bool) (Value, error), value Value) (stopped bool) {
		defer func() { _, stopped = recover().(verificationFault) }()
		New(nil).verifyStoredUnchangedBy(way, value.Type, value)
		return false
	}
	for name, with := range map[string]func(Value) Value{"map": entries, "list": list, "set": set, "value": func(Value) Value { return nan }} {
		// The long way hands out contents of its own, so that no address is equal.
		copied := func(_ string, value Value, _ bool) (Value, error) {
			value.SetList(slices.Clone(value.Coll.GetList()))
			value.SetSet(slices.Clone(value.Coll.GetSet()))
			value.SetMap(maps.Clone(value.Coll.GetMap()))
			return value, nil
		}
		if stops(copied, with(Int(1))) {
			t.Errorf("a %s with a NaN counts as changed", name)
		}
		if name == "value" {
			continue
		}
		changed := func(string, Value, bool) (Value, error) { return with(Int(2)), nil }
		if !stops(changed, with(Int(1))) {
			t.Errorf("a changed element beside the NaN of a %s is not found", name)
		}
	}
}

// Filling a list costs the check in proportion to its size, also when two
// lists are filled in turn.
func TestStoreCheckCopiesInProportion(t *testing.T) {
	machine := New(nil)
	const size = 20000
	copied := [2]int{}
	for n := 1; n <= size; n++ {
		for list := range copied {
			if machine.copiesContents(uint64(list+1), n) {
				copied[list] += n
			}
		}
	}
	for list, elements := range copied {
		if elements < 10*size || elements > 40*size {
			t.Errorf("list %d: %d elements copied for %d stores", list, elements, size)
		}
	}
}

// An array type names its element as much as List<> does.
func TestTypeContextResolvesArrayElements(t *testing.T) {
	machine := typeContextVM(t)
	inClass(machine, "FirstOwner", func() {
		for range 2 {
			if got := machine.resolveAssignableTargetType("Part[]"); got != "List<FirstOwner.Part>" {
				t.Fatalf("Part[] = %q", got)
			}
			if got := machine.resolveAssignableTargetType("String[]"); got != "String[]" {
				t.Fatalf("String[] = %q", got)
			}
		}
		list := List()
		list.Type = "List<FirstOwner.Part>"
		stored, err := machine.coerceAssignable("Part[]", list)
		if err != nil || stored.Type != "List<FirstOwner.Part>" {
			t.Fatalf("a list stored as Part[] has type %q, %v", stored.Type, err)
		}
	})
}

// The storage layer can change the schema without telling the VM.
func TestTypeContextFollowsTheSchema(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{Name: "Owner", Namespace: "pkg"}); err != nil {
		t.Fatal(err)
	}
	machine.FreezeClassLookup()
	inClass(machine, "Owner", func() {
		if got := machine.resolveTypeNameInClass("Owner", "Thing__c"); got != "Thing__c" {
			t.Fatalf("Thing__c = %q before the object exists", got)
		}
		org.Objects["pkg__Thing__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "pkg__Thing__c"}}
		org.ClearRuntimeSchemaStamp()
		if got := machine.resolveTypeNameInClass("Owner", "Thing__c"); got != "pkg__Thing__c" {
			t.Fatalf("Thing__c = %q after the object appeared", got)
		}
	})
}

// A nested enum can take the name String. Text then becomes its constant.
func TestStoredUnchangedLeavesAShadowedStringToCoercion(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	for _, class := range []Class{{Name: "Owner"}, {Name: "Owner.String", EnumValues: []string{"text"}}} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	machine.FreezeClassLookup()
	inClass(machine, "Owner", func() {
		value := String("text")
		if machine.storesUnchanged("String", &value) {
			t.Fatal("the shortcut kept text that coercion turns into an enum constant")
		}
	})
}

type faultingReader struct{}

func (faultingReader) Read([]byte) (int, error) { panic(verificationFault("a kept answer differs")) }

// A run turns a panic into its error. A verify finding must stop it instead.
func TestVerificationFaultIsNotAnApexError(t *testing.T) {
	machine := New(nil)
	machine.uuidRandomReader = faultingReader{}
	program, err := CompileAnonymous("UUID id = UUID.randomUUID();")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, ok := recover().(verificationFault); !ok {
			t.Fatal("the finding did not reach the caller")
		}
	}()
	_, err = machine.Execute(program)
	t.Fatalf("the run ended with %v", err)
}

// A rollback puts an earlier org in the place of the current one, its count of
// schema changes included. An answer from between must not come back when the
// next change makes the count what it was.
func TestTypeContextEndsWithARestoredOrg(t *testing.T) {
	defer SetTypeContextVerification(false)()
	machine := typeContextVM(t)
	add := func(name string) {
		machine.Org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name}}
		machine.Org.ClearRuntimeSchemaStamp()
	}
	ask := func() string { return machine.resolveTypeNameInClass("FirstOwner", "Schema.gizmo") }
	inClass(machine, "FirstOwner", func() {
		if got := ask(); got != "Schema.gizmo" {
			t.Fatalf("unknown object is %q", got)
		}
		backup := snapshotRuntimeOrgState(machine.Org)
		add("Gizmo")
		if got := ask(); got != "Schema.Gizmo" {
			t.Fatalf("the object is %q", got)
		}
		machine.Org.Replace(backup)
		add("Widget")
		if got := ask(); got != "Schema.gizmo" {
			t.Fatalf("after the rollback and another change the object is %q", got)
		}
	})
}
