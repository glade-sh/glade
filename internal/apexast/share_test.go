package apexast

import (
	"fmt"
	"reflect"
	"testing"
)

func init() {
	// Every shared parse is made again in the tests of this package.
	SetVerifyShared(true)
}

func countParses(t *testing.T) *int {
	t.Helper()
	parses := new(int)
	previous := SetSourceObserver(func(string) { *parses++ })
	t.Cleanup(func() { SetSourceObserver(previous) })
	return parses
}

func TestSharedParsesServeLaterReaders(t *testing.T) {
	defer SetVerifyShared(SetVerifyShared(false))
	parses := countParses(t)
	const source = "public class Shared { @TestVisible private Integer one(Integer n) { return n; } }"
	ShareParses()
	t.Cleanup(ReleaseSharedParses)
	first := ParseSource("Shared.cls", source)
	second := ParseSource("Shared.cls", source)
	if *parses != 1 || !reflect.DeepEqual(first, second) || len(first.Declarations) != 1 {
		t.Fatalf("%d parses\n%#v\n%#v", *parses, first, second)
	}
	// What one reader changes, the next does not see.
	first.Declarations[0].Members[0].Parameters[0].Type = "Changed"
	second.Declarations[0].Members[0].Modifiers[0] = "changed"
	third := ParseSource("Shared.cls", source)
	if member := third.Declarations[0].Members[0]; member.Parameters[0].Type != "Integer" || member.Modifiers[0] == "changed" {
		t.Fatalf("a reader's change was kept: %#v", member)
	}
	ParseSource("Other.cls", source)
	ParseSource("Shared.cls", source+" ")
	if *parses != 3 {
		t.Fatalf("%d parses after another path and another text", *parses)
	}
	for range 2 {
		if broken := ParseSource("Broken.cls", "public class Broken {"); len(broken.Diagnostics) == 0 {
			t.Fatal("no diagnostics")
		}
	}
	if *parses != 5 {
		t.Fatalf("%d parses, a source with diagnostics is parsed each time", *parses)
	}
	ReleaseSharedParses()
	ParseSource("Shared.cls", source)
	if *parses != 6 {
		t.Fatalf("%d parses after the release", *parses)
	}
}

// A clone holds every field and shares no slice or pointer with its origin,
// with one exception. The trigger source is shared and read-only: nothing
// writes into it after keepTriggerSource makes it, and Parts gives each reader
// its own declarations.
func TestSharedOutlineCloneSharesNothing(t *testing.T) {
	next := 0
	var fill func(v reflect.Value, depth int)
	fill = func(v reflect.Value, depth int) {
		next++
		switch v.Kind() {
		case reflect.String:
			v.SetString(fmt.Sprintf("s%d", next))
		case reflect.Int:
			v.SetInt(int64(next))
		case reflect.Bool:
			v.SetBool(true)
		case reflect.Pointer:
			v.Set(reflect.New(v.Type().Elem()))
			fill(v.Elem(), depth)
		case reflect.Slice:
			if depth > 0 {
				v.Set(reflect.MakeSlice(v.Type(), 2, 2))
				for i := range v.Len() {
					fill(v.Index(i), depth-1)
				}
			}
		case reflect.Struct:
			for i := range v.NumField() {
				if v.Type() == reflect.TypeFor[File]() && v.Type().Field(i).Name == "trigger" {
					continue // unexported; set below
				}
				fill(v.Field(i), depth)
			}
		default:
			t.Fatalf("the test does not fill a %s", v.Type())
		}
	}
	var file File
	fill(reflect.ValueOf(&file).Elem(), 4)
	file.Diagnostics = nil
	file.trigger = keepTriggerSource("source", TriggerParts{Members: []Declaration{{Name: "Held", Modifiers: []string{"static"}}}})
	cloned := file.clone()
	if !reflect.DeepEqual(cloned, file) {
		t.Fatalf("got  %#v\nwant %#v", cloned, file)
	}
	held := map[uintptr]bool{}
	var walk func(v reflect.Value, visit func(uintptr))
	walk = func(v reflect.Value, visit func(uintptr)) {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				visit(v.Pointer())
				walk(v.Elem(), visit)
			}
		case reflect.Slice:
			if v.Len() > 0 {
				visit(v.Pointer())
			}
			for i := range v.Len() {
				walk(v.Index(i), visit)
			}
		case reflect.Struct:
			for i := range v.NumField() {
				if v.Type() == reflect.TypeFor[File]() && v.Type().Field(i).Name == "trigger" {
					continue
				}
				walk(v.Field(i), visit)
			}
		}
	}
	walk(reflect.ValueOf(file), func(at uintptr) { held[at] = true })
	walk(reflect.ValueOf(cloned), func(at uintptr) {
		if held[at] {
			t.Fatal("the clone shares a slice or pointer")
		}
	})
	if cloned.trigger != file.trigger {
		t.Fatal("the clone does not share the trigger source")
	}
	read := cloned.TriggerSource().Parts("x.trigger", "source")
	read.Members[0].Name, read.Members[0].Modifiers[0] = "Changed", "changed"
	if held := file.TriggerSource().Parts("x.trigger", "source").Members[0]; held.Name != "Held" || held.Modifiers[0] != "static" {
		t.Fatalf("a reader changed the shared trigger source: %#v", held)
	}
}
