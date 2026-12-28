package vm

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Outside a test the subscribers of an immediate event commit on their own. They
// start when the attempt stands, in order, and not at all when it is taken back.
func TestFlowAttemptHoldsLocalPublications(t *testing.T) {
	for _, keep := range []bool{true, false} {
		org := testDataOrg()
		event := storage.ObjectDefinition{APIName: "Re__e", KeyPrefix: "e01", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}, Fields: map[string]storage.Field{"Name__c": {APIName: "Name__c", Type: storage.FieldString}}}
		org.Objects["Re__e"] = storage.ObjectState{Definition: event, Records: map[storage.ID]storage.Record{}}
		machine := New(nil)
		machine.SetOrg(&org)
		var seen []string
		machine.ObserveLocalPlatformEvents(func(row storage.Record) { seen = append(seen, row.Fields["Name__c"].String) })
		result := &Result{Debug: []string{"before"}}
		publish := func(name string) {
			if err := machine.publishFlowCreatedEvents([]storage.Record{{Object: "Re__e", Fields: map[string]storage.Value{"Name__c": storage.StringValue(name)}}}, result); err != nil {
				t.Fatal(err)
			}
		}
		end, _ := machine.beginFlowAttempt(result)
		inner, _ := machine.beginFlowAttempt(result)
		publish("one")
		inner(true)
		publish("two")
		result.Debug = append(result.Debug, "inside")
		machine.limits.QueueableJobs++
		if len(seen) != 0 {
			t.Fatalf("published %q inside the attempt", seen)
		}
		end(keep)
		want, lines, jobs := []string(nil), 1, 0
		if keep {
			want, lines, jobs = []string{"one", "two"}, 2, 1
		}
		if !slices.Equal(seen, want) || len(result.Debug) != lines || machine.limits.QueueableJobs != jobs {
			t.Errorf("keep=%t: events %q, log %q, jobs %d", keep, seen, result.Debug, machine.limits.QueueableJobs)
		}
		publish("after")
		if seen[len(seen)-1] != "after" {
			t.Error("the attempt still holds publications")
		}
	}
}

// An inner and an outer attempt can share one checkpoint. Code between the two
// restores changes the live collections, and must not reach the checkpoint.
func TestStaticCheckpointRestoresTwice(t *testing.T) {
	machine := New(nil)
	list := List(String("a"))
	list.Type = "List<String>"
	entries := Map()
	entries.Type = "Map<String,List<String>>"
	entries.SetMap(map[string]Value{"a": list})
	if err := machine.RegisterClass(Class{Name: "Held", StaticFields: map[string]Field{
		"names":   {Name: "names", Type: "List<String>", Access: "public", Static: true, Value: list},
		"entries": {Name: "entries", Type: "Map<String,List<String>>", Access: "public", Static: true, Value: entries},
	}}); err != nil {
		t.Fatal(err)
	}
	held := func(name string) Value {
		class, _ := machine.lookupClass("Held")
		return class.StaticFields[name].Value
	}
	outer, _ := machine.beginFlowAttempt(&Result{})
	inner, _ := machine.beginFlowAttempt(&Result{})
	if err := machine.beforeAttemptApex(); err != nil {
		t.Fatal(err)
	}
	for _, end := range []func(bool){inner, outer} {
		for _, err := range []error{
			second(machine.callListValueMember("Held.names", held("names"), "add", []Value{String("b")}, &Result{})),
			second(machine.callListValueMember("Held.names", held("names"), "set", []Value{Int(0), String("changed")}, &Result{})),
			second(machine.callMapValueMember("Held.entries", held("entries"), "put", []Value{String("b"), List(String("b"))}, &Result{})),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
		machine.staticInitState = map[string]staticInitState{"later": 1}
		if got := held("names").Coll.GetList(); len(got) != 2 || got[0].Text != "changed" {
			t.Fatalf("list in the attempt %v", got)
		}
		end(false)
		if got := held("names").Coll.GetList(); len(got) != 1 || got[0].Text != "a" {
			t.Fatalf("list %v", got)
		}
		if got := held("entries").Coll.GetMap(); len(got) != 1 || len(got["a"].Coll.GetList()) != 1 {
			t.Fatalf("map %v", got)
		}
		if len(machine.staticInitState) != 0 {
			t.Fatal("a class first used since then counts as initialized")
		}
	}
}

func second(_ Value, _ bool, err error) error { return err }

// Two contents behind one Ref: which one a holder had cannot be told later.
func TestStaticCheckpointLeavesTwoContentsOfOneCollectionAlone(t *testing.T) {
	machine := New(nil)
	first := List(String("a"))
	first.Type = "List<String>"
	other := first
	other.SetList([]Value{String("b")})
	object := Object("Box")
	object.Fields["first"], object.Fields["other"] = first, other
	saved, _ := machine.checkpointStatics()
	if saved.save(object) {
		t.Fatal("saved a collection with two contents")
	}
}

// A change of a collection that not every holder shares searches for them, and
// gives each one new content that the checkpoint has never seen.
func TestStaticCheckpointReachesHoldersFoundByTheSearch(t *testing.T) {
	restore := SetSharedCollectionVerification(true)
	defer restore()
	makes := map[string]func() Value{
		"List": func() Value { return List(String("a")) },
		"Set":  func() Value { return Set(String("a")) },
		"Map": func() Value {
			value := Map()
			value.SetMap(map[string]Value{"s:a": String("a")})
			value.SetMapKeys(map[string]Value{"s:a": String("a")})
			value.SetMapOrder([]string{"s:a"})
			return value
		},
	}
	origins := map[string]func(*VM, *Value){
		"owned":        func(vm *VM, v *Value) { vm.ownConstructed(v) },
		"without":      func(*VM, *Value) {},
		"cached":       func(_ *VM, v *Value) { keepInCache(*v) },
		"copy apart":   func(vm *VM, v *Value) { vm.ownConstructed(v); v.searchNextTime() },
		"splitBacking": func(vm *VM, v *Value) { vm.ownConstructed(v); vm.markSplitBackingRef(v.Ref) },
	}
	size := func(v Value) int { return len(v.Coll.GetList()) + len(v.Coll.GetSet()) + len(v.Coll.GetMap()) }
	for kind, build := range makes {
		for origin, mark := range origins {
			t.Run(kind+" "+origin, func(t *testing.T) {
				machine := New(nil)
				value := build()
				value.Type = map[string]string{"List": "List<String>", "Set": "Set<String>", "Map": "Map<String,String>"}[kind]
				if err := machine.RegisterClass(Class{Name: "Held", StaticFields: map[string]Field{
					"value": {Name: "value", Type: value.Type, Access: "public", Static: true, Value: value},
				}}); err != nil {
					t.Fatal(err)
				}
				static := func() Value {
					class, _ := machine.lookupClass("Held")
					return class.StaticFields["value"].Value
				}
				// The class has a copy of what it was registered with.
				class, _ := machine.lookupClass("Held")
				field := class.StaticFields["value"]
				value = field.Value
				mark(machine, &value)
				field.Value = value
				class.StaticFields["value"] = field
				box := Object("Box")
				box.Fields["value"] = value
				items := List(value)
				items.Type = "List<" + value.Type + ">"
				machine.ownConstructed(&items)
				machine.Globals["local"], machine.Globals["box"], machine.Globals["items"] = value, box, items
				holders := func() map[string]Value {
					out := map[string]Value{
						"static": static(), "local": machine.Globals["local"],
						"field": machine.Globals["box"].Fields["value"], "element": machine.Globals["items"].Coll.GetList()[0],
					}
					if kind == "Map" {
						size, _, err := machine.callSetValueMember("keys", machine.Globals["keys"], "size", nil, &Result{})
						if err != nil {
							t.Fatal(err)
						}
						out["keys"] = List(make([]Value, size.Int)...)
					}
					return out
				}
				if kind == "Map" {
					keys, _, err := machine.callMapValueMember("local", value, "keySet", nil, &Result{})
					if err != nil {
						t.Fatal(err)
					}
					machine.Globals["keys"] = keys
				}
				change := func(name, text string) {
					var err error
					handled := false
					switch held := static(); kind {
					case "List":
						_, handled, err = machine.callListValueMember(name, held, "add", []Value{String(text)}, &Result{})
					case "Set":
						_, handled, err = machine.callSetValueMember(name, held, "add", []Value{String(text)}, &Result{})
					default:
						_, handled, err = machine.callMapValueMember(name, held, "put", []Value{String(text), String(text)}, &Result{})
					}
					if err != nil || !handled {
						t.Fatalf("change: %v %v", handled, err)
					}
				}
				want := func(when string, n int) {
					t.Helper()
					for name, held := range holders() {
						if got := size(held); got != n {
							t.Errorf("%s: %s has %d, want %d", when, name, got, n)
						}
					}
				}
				end, _ := machine.beginFlowAttempt(&Result{})
				if err := machine.beforeAttemptApex(); err != nil {
					t.Fatal(err)
				}
				caller := machine.Globals
				since := machine.collectionMutationSeq
				machine.Globals = map[string]Value{}
				change("Held.value", "x")
				change("Held.value", "y")
				machine.Globals = caller
				machine.refreshCallerEscapedCollectionAliases(caller, since)
				if got := size(caller["local"]); got != 3 {
					t.Fatalf("the attempt left %d in the caller's variable, want 3", got)
				}
				end(false)
				want("taken back", 1)
				change("Held.value", "z")
				want("next change", 2)
			})
		}
	}
	for _, fault := range TakeSharedCollectionFaults() {
		t.Error(fault)
	}
}
