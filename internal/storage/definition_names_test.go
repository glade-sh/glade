package storage

import (
	"maps"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func namedDefinition() ObjectDefinition {
	return ObjectDefinition{
		APIName: "Order__c",
		Fields: map[string]Field{
			"ns__Total__c": {APIName: "ns__Total__c", Type: FieldDecimal},
			"Site__c":      {APIName: "Site__c", Type: FieldReference, ReferenceTo: []string{"Site__c"}},
		},
		Relations: []Relationship{{Field: "Site__c", ParentObjects: []string{"Site__c"}, ParentRelationship: "Site__r"}},
	}
}

func TestDefinitionNamesAreAskedOnce(t *testing.T) {
	defer SetNameVerification(false)()
	definition, owner := namedDefinition(), new(int)
	asked := 0
	ask := func() DefinitionAnswer { asked++; return DefinitionAnswer{Name: "x", OK: true} }
	question := func(definition ObjectDefinition, namespace, name string, number uint8) {
		if answer := AskDefinition(&definition, number, namespace, name, ask); answer.Name != "x" || !answer.OK {
			t.Fatalf("answer = %#v", answer)
		}
	}
	question(definition, "", "Site__r", 1)
	question(definition, "", "Site__r", 1)
	if asked != 2 {
		t.Fatalf("a private definition was asked %d times, want 2", asked)
	}
	KeepDefinitionNames(owner, definition)
	for range 3 {
		question(definition, "", "Site__r", 1)
	}
	if asked != 3 {
		t.Fatalf("a shared definition was asked %d times, want 1", asked-2)
	}
	question(definition, "", "Site__r", 2)
	question(definition, "ns", "Site__r", 1)
	question(definition, "", "site__r", 1)
	if asked != 6 {
		t.Fatal("another question, namespace or spelling got a kept answer")
	}
	runtime.KeepAlive(owner)
}

// A copy that changes anything the answers follow from has no kept answers.
func TestDefinitionNamesEndWithTheDefinition(t *testing.T) {
	definition, owner := namedDefinition(), new(int)
	KeepDefinitionNames(owner, definition)
	if name, ok := ResolveFieldName(definition, "", "total__c"); !ok || name != "ns__Total__c" {
		t.Fatalf("total__c = %q, %v", name, ok)
	}
	if namesOf(&definition) == nil {
		t.Fatal("the shared definition keeps no names")
	}
	for what, change := range map[string]func(*ObjectDefinition){
		"fields":        func(d *ObjectDefinition) { d.Fields = maps.Clone(d.Fields) },
		"relationships": func(d *ObjectDefinition) { d.Relations = slices.Clone(d.Relations) },
		"fewer":         func(d *ObjectDefinition) { d.Relations = d.Relations[:0] },
		"name":          func(d *ObjectDefinition) { d.APIName = "Other__c" },
		"metadata":      func(d *ObjectDefinition) { d.Metadata = map[string]string{"customSettingsType": "Hierarchy"} },
	} {
		changed := definition
		change(&changed)
		if namesOf(&changed) != nil {
			t.Fatalf("a definition with other %s has the kept names", what)
		}
	}
	definition.Fields["Total__c"] = Field{APIName: "Total__c", Type: FieldDecimal}
	if name, ok := ResolveFieldName(definition, "", "total__c"); !ok || name != "Total__c" {
		t.Fatalf("total__c = %q, %v after a field was added", name, ok)
	}
	runtime.KeepAlive(owner)
}

func TestDefinitionNamesLiveAsLongAsAnOwner(t *testing.T) {
	definition := namedDefinition()
	first, second := new([64]int), new([64]int)
	KeepDefinitionNames(first, definition)
	KeepDefinitionNames(second, definition)
	collect := func(gone func() bool) bool {
		for range 200 {
			runtime.GC()
			if gone() {
				return true
			}
			time.Sleep(time.Millisecond)
		}
		return false
	}
	owners := namesOf(&definition)
	runtime.KeepAlive(first)
	if !collect(func() bool { return owners.owners.Load() == 1 }) {
		t.Fatal("the first owner was not dropped")
	}
	if namesOf(&definition) == nil {
		t.Fatal("the names ended before the last owner")
	}
	runtime.KeepAlive(second)
	if !collect(func() bool { return namesOf(&definition) == nil }) {
		t.Fatal("the names outlive every owner")
	}
}

func TestParentRelationshipsAreKept(t *testing.T) {
	defer SetNameVerification(false)()
	definition, owner := namedDefinition(), new(int)
	KeepDefinitionNames(owner, definition)
	asked := 0
	for range 3 {
		got := ParentRelationships(&definition, "", "Site__r", func() []Relationship { asked++; return definition.Relations })
		if len(got) != 1 || got[0].Field != "Site__c" {
			t.Fatalf("parents = %#v", got)
		}
	}
	if asked != 1 {
		t.Fatalf("asked %d times", asked)
	}
	runtime.KeepAlive(owner)
}

// A heap reading counts a text once for all that share its bytes. A kept name
// therefore has the bytes that the answer has without keeping it: those of the
// definition, those of the caller's name, or bytes of its own for each answer.
func TestKeptNamesHaveTheBytesOfAFreshAnswer(t *testing.T) {
	defer SetNameVerification(false)()
	definition := ObjectDefinition{APIName: "Trip__c", Fields: map[string]Field{
		"Total__c": {Type: FieldDecimal}, "ns__Fare__c": {Type: FieldDecimal}, "Place__c": {Type: FieldLocation}, "ns__Home__Street__s": {Type: FieldString},
	}}
	address := func(text string) uintptr { return uintptr(unsafe.Pointer(unsafe.StringData(text))) }
	origin := func(name, answer, other string) string {
		if at, inside := textInside(name, answer); inside {
			return "caller " + strconv.Itoa(at)
		}
		for field := range definition.Fields {
			if sameText(field, answer) {
				return "definition"
			}
		}
		if address(answer) == address(other) {
			return "shared"
		}
		return "own"
	}
	type question struct{ namespace, name string }
	questions := []question{{"", "TOTAL__c"}, {"", "x__Total__c"}, {"", "x__total__c"}, {"ns", "ns__Total__c"}, {"", "fare__c"}, {"ns", "FARE__c"},
		{"", "place__latitude__s"}, {"", "Place__Longitude__s"}, {"", "x__Place__Latitude__s"}, {"ns", "Home__Street__s"}, {"", "missing__c"}}
	ask := func(q question) (string, string) {
		name := strings.Clone(q.name)
		first, ok := ResolveFieldName(definition, q.namespace, name)
		second, _ := ResolveFieldName(definition, q.namespace, name)
		if !ok {
			return "", "none"
		}
		return first, origin(name, first, second) + ", " + origin(name, second, first)
	}
	wanted, seen := map[question]string{}, map[string]bool{}
	for _, q := range questions {
		_, wanted[q] = ask(q)
		seen[strings.Fields(wanted[q])[0]] = true
	}
	if !seen["caller"] || !seen["definition,"] || !seen["own,"] {
		t.Fatalf("the questions cover %v", wanted)
	}
	owner := new(int)
	KeepDefinitionNames(owner, definition)
	for turn := range 3 {
		for _, q := range questions {
			if name, got := ask(q); got != wanted[q] {
				t.Errorf("turn %d: %q in %q is %q from %s, without keeping it from %s", turn, q.name, q.namespace, name, got, wanted[q])
			}
		}
	}
	runtime.KeepAlive(owner)
}

func TestKeptParentHasTheNameOfItsCaller(t *testing.T) {
	definition, owner := namedDefinition(), new(int)
	KeepDefinitionNames(owner, definition)
	declared := definition.Relations[0]
	for range 3 {
		caller := strings.Clone("Site__r")
		got := ParentRelationships(&definition, "", caller, func() []Relationship { return []Relationship{declared, {Field: "Site__c", ParentRelationship: caller}} })
		if !sameText(got[1].ParentRelationship, caller) || !sameText(got[0].ParentRelationship, declared.ParentRelationship) {
			t.Fatal("a kept parent has the name of another caller")
		}
	}
	runtime.KeepAlive(owner)
}
