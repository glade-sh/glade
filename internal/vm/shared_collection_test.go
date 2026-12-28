package vm

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSettingAPartOfACopyLeavesTheOriginal(t *testing.T) {
	list := List(Int(1), Int(2))
	copied := list
	copied.SetList(append(copied.Coll.GetList(), Int(3)))
	if len(list.Coll.GetList()) != 2 || len(copied.Coll.GetList()) != 3 {
		t.Fatalf("original has %d elements, copy %d", len(list.Coll.GetList()), len(copied.Coll.GetList()))
	}
	copied = list
	copied.Coll.GetList()[0] = Int(9)
	if list.Coll.GetList()[0].Int != 9 {
		t.Fatal("copies of a Value share the elements")
	}

	mapped := Map()
	copied = mapped
	copied.SetMapOrder([]string{"a"})
	if mapped.Coll.GetMapOrder() != nil || len(copied.Coll.GetMapOrder()) != 1 {
		t.Fatal("the key order of a copy reached the original")
	}

	set := Set(String("a"))
	copied = appendSetEntry(set, String("b"), setInsertionHash{})
	if len(set.Coll.GetSet()) != 1 || len(copied.Coll.GetSet()) != 2 {
		t.Fatal("a member added to a copy reached the original")
	}
}

func TestValueWithoutCollectionHasNoColl(t *testing.T) {
	value := Value{Kind: ValueList, Coll: NewColl(Coll{})}
	if value.Coll != nil {
		t.Fatal("an empty literal made a Coll")
	}
	value.SetList([]Value{})
	if value.Coll == nil || value.Coll.GetList() == nil {
		t.Fatal("a list without elements is not a value without a list")
	}
	value.SetList(nil)
	if !reflect.DeepEqual(value, Value{Kind: ValueList}) {
		t.Fatalf("a removed list left %#v", value)
	}
}

func TestReadingJSONIntoAValueKeepsWhatItDoesNotName(t *testing.T) {
	value := Value{Kind: ValueList, Static: "List<Integer>", Ref: 7}
	value.SetMapOrder([]string{"kept"})
	if err := json.Unmarshal([]byte(`{"kind":"list","list":[{"kind":"integer","int":4}]}`), &value); err != nil {
		t.Fatal(err)
	}
	if value.Static != "List<Integer>" || value.Ref != 7 || len(value.Coll.GetMapOrder()) != 1 || value.Coll.GetList()[0].Int != 4 {
		t.Fatalf("got %#v", value)
	}
}

func TestAddMapOrderKeepsCopiesApart(t *testing.T) {
	first := Map()
	first.AddMapOrder("a")
	second, third := first, first
	second.AddMapOrder("b")
	third.AddMapOrder("c")
	for name, test := range map[string]struct {
		value Value
		want  []string
	}{"first": {first, []string{"a"}}, "second": {second, []string{"a", "b"}}, "third": {third, []string{"a", "c"}}} {
		if got := test.value.Coll.GetMapOrder(); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s = %v, want %v", name, got, test.want)
		}
	}
	var value Value
	allocs := testing.AllocsPerRun(100, func() {
		value = Value{}
		value.AddMapOrder("a")
	})
	if got := value.Coll.GetMapOrder(); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("a value without content = %v", got)
	}
	if allocs > 1 {
		t.Errorf("the first key took %.0f allocations, want one", allocs)
	}
}

func TestPublishedChangeReachesEveryHolder(t *testing.T) {
	machine := New(nil)
	list := List(Int(1))
	machine.ownConstructed(&list)
	object := Object("Holder")
	object.Fields["items"] = list
	machine.Globals["object"], machine.Globals["list"] = object, list
	if _, handled, err := machine.callListValueMember("list", list, "add", []Value{Int(2)}, &Result{}); err != nil || !handled {
		t.Fatalf("add: %v %v", handled, err)
	}
	for name, holder := range map[string]Value{"variable": machine.Globals["list"], "field": object.Fields["items"], "copy": list} {
		if len(holder.Coll.GetList()) != 2 {
			t.Errorf("%s has %d elements, want 2", name, len(holder.Coll.GetList()))
		}
	}
	other := cloneValue(list)
	machine.Globals["other"] = other
	if _, _, err := machine.callListValueMember("other", other, "add", []Value{Int(3)}, &Result{}); err != nil {
		t.Fatal(err)
	}
	if len(list.Coll.GetList()) != 2 || len(machine.Globals["other"].Coll.GetList()) != 3 {
		t.Error("a change of a clone reached the list it was cloned from")
	}
}

func TestAChangedMarkReachesEveryHolder(t *testing.T) {
	machine := New(nil)
	set := Set()
	set.Type = "Set<String>"
	machine.ownConstructed(&set)
	names := Set(String("b"), String("a"))
	names.Type, names.describeKeySetText = "Set<String>", true
	machine.Globals["set"], machine.Globals["other"] = set, set
	for round := 0; round < 2; round++ {
		if _, handled, err := machine.callSetValueMember("set", machine.Globals["set"], "addAll", []Value{names}, &Result{}); err != nil || !handled {
			t.Fatalf("addAll: %v %v", handled, err)
		}
	}
	for _, name := range []string{"set", "other"} {
		if held := machine.Globals[name]; !held.describeKeySetText || len(held.Coll.GetSet()) != 2 {
			t.Errorf("%s: mark %v, %d members", name, held.describeKeySetText, len(held.Coll.GetSet()))
		}
	}
}

func TestAFailedAddAllChangesNothing(t *testing.T) {
	machine := New(nil)
	for _, test := range []struct {
		value Value
		call  func(string, Value, string, []Value, *Result) (Value, bool, error)
	}{{List(Int(1)), machine.callListValueMember}, {Set(Int(1)), machine.callSetValueMember}} {
		value := test.value
		value.Type = map[ValueKind]string{ValueList: "List<Integer>", ValueSet: "Set<Integer>"}[value.Kind]
		machine.ownConstructed(&value)
		machine.Globals["value"] = value
		if _, _, err := test.call("value", value, "addAll", []Value{List(Int(2), String("not a number"))}, &Result{}); err == nil {
			t.Fatalf("%s took a text", value.Type)
		}
		if got := len(collectionMembers(machine.Globals["value"])); got != 1 {
			t.Errorf("%s has %d elements after a failed addAll, want 1", value.Type, got)
		}
	}
}

func TestAnOwnedCollectionChangesWithoutANewContent(t *testing.T) {
	machine := New(nil)
	list, set, mapped := List(), Set(), Map()
	list.Type, set.Type, mapped.Type = "List<Integer>", "Set<Integer>", "Map<String,Integer>"
	for name, value := range map[string]*Value{"list": &list, "set": &set, "map": &mapped} {
		machine.ownConstructed(value)
		machine.Globals[name] = *value
	}
	for i := int64(0); i < 5; i++ {
		for name, args := range map[string][]Value{"list": {Int(i)}, "set": {Int(i)}, "map": {String(strconv.FormatInt(i, 10)), Int(i)}} {
			method := "add"
			if name == "map" {
				method = "put"
			}
			if _, handled, err := machine.callValueMember(name, machine.Globals[name], method, args, &Result{}); err != nil || !handled {
				t.Fatalf("%s: %v %v", name, handled, err)
			}
		}
	}
	for name, value := range map[string]Value{"list": list, "set": set, "map": mapped} {
		if held := machine.Globals[name]; held.Coll != value.Coll || value.Coll.fwd != nil {
			t.Errorf("%s: a change replaced the content that its holders share", name)
		}
	}
	if len(list.Coll.List) != 5 || len(set.Coll.Set) != 5 || len(mapped.Coll.Map) != 5 || len(mapped.Coll.MapOrder) != 5 {
		t.Errorf("list %d, set %d, map %d, order %d, want 5 each", len(list.Coll.List), len(set.Coll.Set), len(mapped.Coll.Map), len(mapped.Coll.MapOrder))
	}
}

// searchForHolders brings the search for other holders back for one test.
func searchForHolders(t *testing.T) {
	previous := sharedCollectionsOff
	sharedCollectionsOff = true
	t.Cleanup(func() { sharedCollectionsOff = previous })
}

func TestAnOwnedMapIsNotSearchedFor(t *testing.T) {
	put := func() ScopeAliasPerfCounters {
		machine := New(nil)
		mapped := Map()
		mapped.Type = "Map<String,Integer>"
		machine.ownConstructed(&mapped)
		machine.Globals["map"], machine.Globals["held"] = mapped, List(mapped)
		recorder := NewPerfRecorder()
		machine.SetPerfRecorder(recorder)
		if _, handled, err := machine.callValueMember("map", mapped, "put", []Value{String("a"), Int(1)}, &Result{}); err != nil || !handled {
			t.Fatalf("put: %v %v", handled, err)
		}
		held := machine.Globals["held"]
		if got := len(held.Coll.GetList()[0].Coll.GetMapOrder()); got != 1 {
			t.Fatalf("the map in the list has %d keys, want 1", got)
		}
		return recorder.Snapshot().ScopeAlias
	}
	if stats := put(); stats.Calls != 0 {
		t.Errorf("a put into an owned map searched %d times", stats.Calls)
	}
	t.Run("without sharing", func(t *testing.T) {
		searchForHolders(t)
		if stats := put(); stats.Calls == 0 {
			t.Error("the search did not run")
		}
	})
}

func TestVerificationFindsAHolderWithOtherContent(t *testing.T) {
	machine := New(nil)
	list := List(Int(1))
	machine.ownConstructed(&list)
	stale := list
	stale.Coll = NewColl(Coll{List: []Value{Int(1)}})
	machine.Globals["list"], machine.Globals["stale"] = list, stale
	if faults := SharedCollectionFaultsIn(func() { machine.callListValueMember("list", list, "add", []Value{Int(2)}, &Result{}) }); len(faults) == 0 {
		t.Fatal("a holder with other content was not found")
	}
}

// A value that is stored under a declared type stays the same collection.
func TestACoercedCollectionKeepsOneContent(t *testing.T) {
	for _, test := range []struct {
		name, declared string
		value          Value
		add            Value
	}{
		{"set", "Set<String>", Set(String("a")), String("b")},
		{"list as iterable", "Iterable<String>", List(String("a")), String("b")},
		{"set as iterable", "Iterable<String>", Set(String("a")), String("b")},
		{"converted set", "Set<String>", Set(Value{Kind: ValueString, Type: "Id", Text: "001000000000001AAA"}), String("b")},
	} {
		t.Run(test.name, func(t *testing.T) {
			machine := New(nil)
			value := test.value
			if value.Type = "Set<String>"; value.Kind == ValueList {
				value.Type = "List<String>"
			}
			machine.ownConstructed(&value)
			held, err := machine.coerceToDeclared(test.declared, value, false)
			if err != nil {
				t.Fatal(err)
			}
			if held.Ref != value.Ref {
				t.Fatal("the conversion made another collection")
			}
			machine.Globals["value"], machine.Globals["held"] = value, held
			for _, name := range []string{"value", "held"} {
				if _, handled, err := machine.callValueMember(name, machine.Globals[name], "add", []Value{test.add}, &Result{}); err != nil || !handled {
					t.Fatalf("add through %s: %v %v", name, handled, err)
				}
				test.add = String("c")
				if a, b := collectionMembers(machine.Globals["value"]), collectionMembers(machine.Globals["held"]); len(a) != len(b) {
					t.Fatalf("after an add through %s the holders have %d and %d elements", name, len(a), len(b))
				}
			}
		})
	}
}

// A list that no Apex constructor made has one content from the moment an
// expression hands it over: the holder in an object is out of reach of the
// search when another method changes the list.
func TestACollectionFromAQueryOrCallHasOneContent(t *testing.T) {
	for name, source := range map[string]string{
		"split":              `'a,b'.split(',')`,
		"JSON.deserialize":   `(List<String>) JSON.deserialize('["a","b"]', List<String>.class)`,
		"values":             `new Map<String, String>{ 'x' => 'a', 'y' => 'b' }.values()`,
		"clone":              `new List<String>{ 'a', 'b' }.clone()`,
		"list of a set":      `new List<String>(new Set<String>{ 'a', 'b' })`,
		"new list":           `new List<String>{ 'a', 'b' }`,
		"untyped, inner map": `(List<Object>) ((Map<String, Object>) JSON.deserializeUntyped('{"k":["a","b"]}')).get('k')`,
	} {
		t.Run(name, func(t *testing.T) {
			machine := New(nil)
			element := "String"
			if name == "untyped, inner map" {
				element = "Object"
			}
			program, err := CompileAnonymous(`List<` + element + `> first = ` + source + `; List<Object> holder = new List<Object>{ first }; List<` + element + `> second = first; first.add('c'); second.add('d');
System.debug('SIZES ' + first.size() + ' ' + second.size() + ' ' + ((List<` + element + `>) holder[0]).size());`)
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(result.Debug, "\n"); !strings.Contains(got, "SIZES 4 4 4") {
				t.Errorf("got %s, want 4 for each holder", got)
			}
			if c := machine.Globals["first"].Coll.root(); c == nil || !c.owned {
				t.Error("the list has no owner")
			}
		})
	}
}

func TestVerificationFindsACacheThatApexChanged(t *testing.T) {
	machine := New(nil)
	list := List(Int(1))
	machine.ownConstructed(&list)
	machine.customDataCache = map[string]Value{"key": list}
	machine.Globals["list"] = list
	if faults := SharedCollectionFaultsIn(func() { machine.callListValueMember("list", list, "add", []Value{Int(2)}, &Result{}) }); len(faults) == 0 {
		t.Fatal("the cache was not found")
	}
}

func TestACachedCollectionKeepsItsContent(t *testing.T) {
	machine := New(nil)
	kept := keepInCache(List(Int(1)))
	machine.customDataCache = map[string]Value{"key": kept}
	machine.adoptCollection(&kept)
	machine.Globals["list"], machine.Globals["other"] = kept, kept
	if _, _, err := machine.callListValueMember("list", kept, "add", []Value{Int(2)}, &Result{}); err != nil {
		t.Fatal(err)
	}
	if got := len(machine.customDataCache["key"].Coll.GetList()); got != 1 {
		t.Errorf("the cache has %d elements, want 1", got)
	}
	for _, name := range []string{"list", "other"} {
		if got := len(machine.Globals[name].Coll.GetList()); got != 2 {
			t.Errorf("%s has %d elements, want 2", name, got)
		}
	}
}

func TestEveryFieldWithValuesIsKnown(t *testing.T) {
	machine := reflect.TypeOf(VM{})
	left := map[string]bool{}
	for name := range cacheFields {
		left[name] = true
	}
	for name := range liveFields {
		if left[name] {
			t.Errorf("%s is in both lists", name)
		}
		left[name] = true
	}
	for i := range machine.NumField() {
		field := machine.Field(i)
		if holdsValues(field.Type) && !left[field.Name] {
			t.Errorf("vm.%s (%s) holds values: put it into cacheFields, and call keepInCache where it is filled, or into liveFields", field.Name, field.Type)
		}
		delete(left, field.Name)
	}
	for name := range left {
		t.Errorf("the VM has no field %s", name)
	}
}

// A member written in Go changes the list in a field of its object and tells
// nobody. The variable that got the list before keeps the old content, and the
// next change by Apex reaches both, with one content for both or without.
func TestAChangeNobodyPublishedIsStillFoundByTheSearch(t *testing.T) {
	change := func(t *testing.T) (kept, taken, field Value) {
		machine := New(nil)
		list := List(Int(1))
		machine.ownConstructed(&list)
		object := Object("Holder")
		object.Fields["items"] = list
		machine.Globals["object"], machine.Globals["taken"] = object, list
		for round := int64(2); round < 4; round++ {
			items := object.Fields["items"]
			items.SetList(append(items.Coll.GetList(), Int(round)))
			object.Fields["items"] = items
		}
		kept = List(machine.Globals["taken"].Coll.GetList()...)
		if _, handled, err := machine.callListValueMember("taken", machine.Globals["taken"], "add", []Value{Int(9)}, &Result{}); err != nil || !handled {
			t.Fatalf("add: %v %v", handled, err)
		}
		return kept, machine.Globals["taken"], object.Fields["items"]
	}
	kept, taken, field := change(t)
	if taken.Coll.root() != field.Coll.root() {
		t.Error("the variable and the field have two contents after the change")
	}
	if c := taken.Coll.root(); !c.owned || c.apart != 0 {
		t.Errorf("after the search: owned %v, %d copies apart", c.owned, c.apart)
	}
	t.Run("without sharing", func(t *testing.T) {
		searchForHolders(t)
		keptBefore, takenBefore, fieldBefore := change(t)
		for name, pair := range map[string][2]Value{"kept": {kept, keptBefore}, "taken": {taken, takenBefore}, "field": {field, fieldBefore}} {
			if got, want := pair[0].String(), pair[1].String(); got != want {
				t.Errorf("%s is %s, and %s with the search alone", name, got, want)
			}
		}
	})
}

func TestACloneIsNotAnUnpublishedChange(t *testing.T) {
	machine := New(nil)
	set := Set(String("a"))
	machine.ownConstructed(&set)
	machine.Globals["set"] = set
	clone, handled, err := machine.callSetValueMember("set", set, "clone", nil, &Result{})
	if err != nil || !handled {
		t.Fatalf("clone: %v %v", handled, err)
	}
	machine.adoptCollection(&clone)
	if c := clone.Coll.root(); !c.owned || c.ref != clone.Ref {
		t.Error("the clone has no owner")
	}
	if c := set.Coll.root(); !c.owned || c.apart != 0 {
		t.Errorf("the set it was cloned from: owned %v, %d copies apart", c.owned, c.apart)
	}
}

// Every holder gets the converted members, so the heap figures follow them.
func TestAConversionTellsTheHeapWhatEveryHolderGets(t *testing.T) {
	for _, test := range []struct{ name, made, declared string }{
		{"set", "Set<Id>", "Set<String>"},
		{"set as iterable", "Set<Id>", "Iterable<String>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			machine := New(nil)
			set := Set(Value{Kind: ValueString, Type: "Id", Text: "001000000000001AAA"}, Value{Kind: ValueString, Type: "Id", Text: "001000000000002AAA"})
			set.Type = test.made
			machine.ownConstructed(&set)
			machine.Globals["set"] = set
			before := machine.currentHeapSizeFullWalk()
			machine.hb.seed()
			machine.hb.bytes = before
			held, err := machine.coerceToDeclared(test.declared, set, false)
			if err != nil {
				t.Fatal(err)
			}
			if held.Coll.root() != set.Coll.root() {
				t.Fatal("the conversion made another collection")
			}
			machine.Globals["held"] = held
			after := machine.currentHeapSizeFullWalk()
			if after == before {
				t.Fatalf("the members are not larger (%d bytes), so nothing is compared", after)
			}
			if machine.hb.valid && machine.hb.bytes < after {
				t.Errorf("the bound says %d bytes, the walk finds %d", machine.hb.bytes, after)
			}
		})
	}
}

// Passing an unpublished copy through a conversion does not publish it.
func TestAConversionLeavesAnUnpublishedCopyApart(t *testing.T) {
	machine := New(nil)
	set := Set(Value{Kind: ValueString, Type: "Id", Text: "001000000000001AAA"})
	set.Type = "Set<Id>"
	machine.ownConstructed(&set)
	kept := set
	kept.SetSet(append(kept.Coll.GetSet(), Value{Kind: ValueString, Type: "Id", Text: "001000000000002AAA"}))
	for _, declared := range []string{"Set<Id>", "Set<String>", "Iterable<String>"} {
		if _, err := machine.coerceToDeclared(declared, kept, false); err != nil {
			t.Fatal(err)
		}
		if got := len(set.Coll.GetSet()); got != 1 {
			t.Fatalf("%s: the set taken before has %d members, want 1", declared, got)
		}
	}
}

// The map keeps its own child list. A fresh read from the record gives
// another list. A cast of either list held as Object always fails.
//
// NATIVE internal/apextest/testdata/conformance/child_list_cast_to_record/org.tsv ChcT.removeMap2, removeFromMap2, removeRecord2, removeFromRecord2 istest 50.0, 62.0, 67.0, 68.0
func TestChildListsInPopulatedFieldsKeepTheirOwnMembership(t *testing.T) {
	const start = "Account made = new Account(Name = 'p'); insert made; insert new List<Contact>{ new Contact(LastName = 'c', AccountId = made.Id), new Contact(LastName = 'd', AccountId = made.Id) };\n" +
		"Account a = [SELECT Id, (SELECT Id, LastName FROM Contacts) FROM Account LIMIT 1]; Map<String, Object> m = a.getPopulatedFieldsAsMap(); Object fromMap = m.get('Contacts'); Object fromRecord = a.getSObjects('Contacts');\n"
	const look = "\nString said = ''; for (Object held : new List<Object>{ m.get('Contacts'), a.getSObjects('Contacts'), fromMap, fromRecord }) { try { SObject row = (SObject) held; said += 'cast ' + ((List<SObject>) held).size() + '; '; } catch (Exception e) { said += e.getTypeName() + ' ' + e.getMessage() + ' ' + ((List<SObject>) held).size() + '; '; } } System.debug(said);"
	const refused = "System.TypeException Invalid conversion from runtime type List<Contact> to SObject "
	const one, both = refused + "1; ", refused + "2; "
	// Each answer is for the map read again, getSObjects again, and the two lists taken before the change.
	for _, test := range []struct{ name, change, want string }{
		{"no change", "", both + both + both + both},
		{"map's list", "((List<SObject>) m.get('Contacts')).remove(0);", one + both + one + both},
		{"record's list", "a.getSObjects('Contacts').remove(0);", both + both + both + both},
		{"map's list, taken before", "((List<SObject>) fromMap).remove(0);", one + both + one + both},
		{"record's list, taken before", "((List<SObject>) fromRecord).remove(0);", both + both + both + one},
	} {
		t.Run(test.name, func(t *testing.T) {
			program, err := CompileAnonymous(start + test.change + look)
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			contact := storage.ObjectState{Definition: storage.ObjectDefinition{
				APIName: "Contact", KeyPrefix: "003",
				Fields: map[string]storage.Field{
					"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
					"LastName":  {APIName: "LastName", Type: storage.FieldString},
				},
				Relations: []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, ParentRelationship: "Account", ChildRelationship: "Contacts"}},
			}}
			contact.SetRecords(make(map[storage.ID]storage.Record))
			org.Objects["Contact"] = contact
			machine := New(nil)
			machine.SetOrg(&org)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := strings.Join(result.Debug, "\n"), test.want; got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

// A written element does not make Apex the owner of what a cache keeps.
func TestAnElementWrittenIntoCachedContentGivesItNoOwner(t *testing.T) {
	machine := New(nil)
	kept := keepInCache(List(Int(1), Int(2)))
	machine.Globals["list"] = kept
	for _, call := range []struct {
		method string
		args   []Value
	}{{"set", []Value{Int(0), Int(5)}}, {"add", []Value{Int(3)}}, {"add", []Value{Int(4)}}} {
		if _, handled, err := machine.callListValueMember("list", machine.Globals["list"], call.method, call.args, &Result{}); err != nil || !handled {
			t.Fatalf("%s: %v %v", call.method, handled, err)
		}
	}
	if got := len(kept.Coll.GetList()); got != 2 {
		t.Errorf("the cache holds %d elements, want the 2 it kept", got)
	}
	if got := machine.Globals["list"]; len(got.Coll.GetList()) != 4 || !got.Coll.root().owned {
		t.Errorf("the variable holds %d elements, owned %v, want 4 with an owner", len(got.Coll.GetList()), got.Coll.root().owned)
	}
}

// A copy of an empty collection is another collection, too. With no element to
// copy nothing is set, and the copy must not keep the content of the original.
func TestACloneOfAnEmptyCollectionIsAnother(t *testing.T) {
	kinds := map[string]struct{ made, add, sort string }{
		"List": {"new List<Integer>{ 1 }", "%s.add(%d);", "one.sort();"},
		"Set":  {"new Set<Integer>{ 1 }", "%s.add(%d);", ""},
		"Map":  {"new Map<Integer, Integer>{ 1 => 1 }", "%s.put(%[2]d, %[2]d);", ""},
	}
	types := map[string]string{"List": "List<Integer>", "Set": "Set<Integer>", "Map": "Map<Integer, Integer>"}
	for kind, use := range kinds {
		for name, prepare := range map[string]string{
			"new":                     types[kind] + " one = new " + types[kind] + "();",
			"cleared":                 types[kind] + " one = " + use.made + "; one.clear();",
			"removed":                 types[kind] + " one = " + use.made + "; one.remove(" + map[string]string{"List": "0", "Set": "1", "Map": "1"}[kind] + ");",
			"sorted":                  types[kind] + " one = new " + types[kind] + "(); " + use.sort,
			"clone of a cleared one":  types[kind] + " zero = " + use.made + "; zero.clear(); " + types[kind] + " one = zero.clone();",
			"cleared clone of a full": types[kind] + " zero = " + use.made + "; " + types[kind] + " one = zero.clone(); one.clear();",
		} {
			t.Run(kind+" "+name, func(t *testing.T) {
				program, err := CompileAnonymous(prepare + " " + types[kind] + " two = one.clone(); " + fmt.Sprintf(use.add, "one", 7) +
					" String said = one.size() + ' ' + two.size(); " + fmt.Sprintf(use.add, "two", 8) + fmt.Sprintf(use.add, "two", 9) + " System.debug(said + ' ' + one.size() + ' ' + two.size());")
				if err != nil {
					t.Fatal(err)
				}
				result, err := New(nil).Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.Join(result.Debug, "\n"); got != "1 0 1 2" {
					t.Errorf("sizes %s, want 1 0 1 2", got)
				}
			})
		}
	}
}

// The same for the copies that members written in Go make.
func TestACopyOfAnEmptyCollectionHasItsOwnContent(t *testing.T) {
	none, zero := List(), List()
	none.Coll, zero.Coll = &Coll{}, &Coll{List: []Value{}}
	for name, copyOf := range map[string]func(Value) Value{
		"shallow copy": shallowCopyListValue, "describe": privateDescribeCollection, "set controller": standardSetCopyList,
	} {
		for content, original := range map[string]Value{"nil": none, "of length 0": zero} {
			t.Run(name+" "+content, func(t *testing.T) {
				machine := New(nil)
				original.Ref, original.Coll = newValueRef(), &Coll{List: original.Coll.List}
				made := copyOf(original)
				machine.ownConstructed(&original)
				if made.Ref == original.Ref || made.Coll != nil && made.Coll.root() == original.Coll.root() {
					t.Fatal("the copy has the content of the original")
				}
				machine.setList(&original, []Value{Int(1)})
				if got := len(made.Coll.GetList()); got != 0 {
					t.Errorf("the copy has %d elements after an add to the original", got)
				}
			})
		}
	}
}

func TestVerificationFindsACopyWithTheContentOfTheOriginal(t *testing.T) {
	machine := New(nil)
	list := List(Int(1))
	machine.ownConstructed(&list)
	copied := list
	copied.Ref = newValueRef()
	if faults := SharedCollectionFaultsIn(func() { machine.adoptCollection(&copied) }); len(faults) == 0 {
		t.Fatal("a copy with the content of the original was not found")
	}
}

// A member that makes a changed copy and drops it, or keeps it to itself, does
// not bring back the time when only the holders that a search finds saw a change.
func TestADroppedCopyDoesNotHideAChange(t *testing.T) {
	machine := New(nil)
	list := List(Int(1))
	machine.ownConstructed(&list)
	unreachable := list // as in a field that no search looks into
	object := Object("Holder")
	object.Fields["items"] = list
	machine.Globals["list"], machine.Globals["object"] = list, object

	dropped := list
	dropped.SetList([]Value{Int(7)})
	kept := list
	kept.SetList([]Value{Int(1), Int(8)})
	object.Fields["items"] = kept
	for n := int64(2); n < 4; n++ {
		if _, handled, err := machine.callListValueMember("list", machine.Globals["list"], "add", []Value{Int(n)}, &Result{}); err != nil || !handled {
			t.Fatalf("add: %v %v", handled, err)
		}
		for name, holder := range map[string]Value{"variable": machine.Globals["list"], "field": object.Fields["items"], "unreachable": unreachable} {
			if got := len(holder.Coll.GetList()); got != int(n) {
				t.Errorf("after %d adds: %s has %d elements, want %d", n-1, name, got, n)
			}
		}
	}
	if c := list.Coll.root(); c.apart != 0 {
		t.Errorf("%d copies still count as apart", c.apart)
	}
}

// A list has its object from the start, also when Go code made it without any
// content. Without one two holders could not see the same first element.
func TestAnEmptyCollectionHasOneContent(t *testing.T) {
	for name, source := range map[string]string{
		"deepClone of a cleared list":   "List<Account> made = new List<Account>{ new Account(Name = 'a') }; made.clear(); List<Account> first = made.deepClone();",
		"deepClone of a new list":       "List<Account> first = new List<Account>().deepClone();",
		"query without rows":            "List<Account> first = [SELECT Id FROM Account WHERE Name = 'nobody'];",
		"child rows of a childless row": "insert new Account(Name = 'p'); List<Contact> first = [SELECT Id, (SELECT Id FROM Contacts) FROM Account LIMIT 1].Contacts;",
	} {
		t.Run(name, func(t *testing.T) {
			program, err := CompileAnonymous(source + "\nObject second = first;")
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			contact := storage.ObjectState{Definition: storage.ObjectDefinition{
				APIName: "Contact", KeyPrefix: "003",
				Fields: map[string]storage.Field{
					"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
					"LastName":  {APIName: "LastName", Type: storage.FieldString},
				},
				Relations: []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, ParentRelationship: "Account", ChildRelationship: "Contacts"}},
			}}
			contact.SetRecords(make(map[storage.ID]storage.Record))
			org.Objects["Contact"] = contact
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			first, second := machine.Globals["first"], machine.Globals["second"]
			if c := first.Coll.root(); c == nil || !c.owned || c != second.Coll.root() {
				t.Errorf("no common content with an owner: %+v and %+v", first.Coll, second.Coll)
			}
		})
	}
}

func TestStoringAClearedSetIsNoFault(t *testing.T) {
	machine := New(nil)
	set := Set(Int(1))
	set.Type = "Set<Integer>"
	machine.ownConstructed(&set)
	machine.Globals["set"] = set
	if _, handled, err := machine.callSetValueMember("set", set, "clear", nil, &Result{}); err != nil || !handled {
		t.Fatalf("clear: %v %v", handled, err)
	}
	machine.verifyStoredUnchanged("Set<Integer>", machine.Globals["set"])
}

// Without a share of the describe catalog the VM itself keeps the map that it
// hands out. A clear empties the one Apex got and no other.
//
// NATIVE review_round11 gw_chained_clear
func TestClearingAGlobalDescribeMapLeavesTheNextOneWhole(t *testing.T) {
	program, err := CompileAnonymous(`
Integer before = Schema.getGlobalDescribe().size();
System.assert(before > 0);
Schema.getGlobalDescribe().clear();
System.assertEquals(before, Schema.getGlobalDescribe().size());
Map<String, Schema.SObjectType> held = Schema.getGlobalDescribe();
held.clear();
System.assertEquals(0, held.size());
System.assertEquals(before, Schema.getGlobalDescribe().size());
`)
	if err != nil {
		t.Fatal(err)
	}
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestMapEqualityReusesStoredOrder(t *testing.T) {
	value := Map()
	for _, key := range []string{"z", "b", "a"} {
		value.Coll.GetMap()[key] = Int(1)
		value.AddMapOrder(key)
	}
	allocs := testing.AllocsPerRun(100, func() {
		keys := mapEqualityKeys(value)
		if &keys[0] != &value.Coll.GetMapOrder()[0] {
			t.Fatal("copied the stored order")
		}
	})
	if allocs != 0 {
		t.Fatalf("reading the stored order allocated %v times", allocs)
	}
	value.SetMapOrder([]string{"z"})
	if got := mapEqualityKeys(value); !reflect.DeepEqual(got, []string{"z", "a", "b"}) {
		t.Fatalf("partial order gave %v", got)
	}
}
