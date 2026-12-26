package startupcache

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
	"testing"

	savedclass "github.com/glade-sh/glade/internal/startupcache/savedclass"
	"github.com/glade-sh/glade/internal/vm"
)

func exportedFields(t reflect.Type) map[string]reflect.Type {
	out := map[string]reflect.Type{}
	for i := range t.NumField() {
		switch field := t.Field(i); {
		case !field.IsExported():
		case field.Name == "Coll": // The parts of a collection, wherever a Value keeps them.
			for name, typ := range exportedFields(field.Type.Elem()) {
				out[name] = typ
			}
		default:
			out[field.Name] = field.Type
		}
	}
	return out
}

// The saved types have to name every field that gob saw in the VM's own types.
func TestSavedClassHasEveryFieldOfAClass(t *testing.T) {
	inSavedForm := map[reflect.Type]reflect.Type{
		reflect.TypeOf(vm.ValueKind("")):      reflect.TypeOf(""),
		reflect.TypeOf(vm.Value{}):            reflect.TypeOf(savedclass.Value{}),
		reflect.TypeOf([]vm.Value{}):          reflect.TypeOf([]savedclass.Value{}),
		reflect.TypeOf(map[string]vm.Value{}): reflect.TypeOf(map[string]savedclass.Value{}),
		reflect.TypeOf(map[string]vm.Field{}): reflect.TypeOf(map[string]savedclass.Field{}),
	}
	for _, test := range []struct{ live, saved any }{{vm.Class{}, savedclass.Class{}}, {vm.Field{}, savedclass.Field{}}, {vm.Value{}, savedclass.Value{}}} {
		want, got := exportedFields(reflect.TypeOf(test.live)), exportedFields(reflect.TypeOf(test.saved))
		for name, typ := range want {
			if saved, ok := inSavedForm[typ]; ok {
				typ = saved
			}
			if got[name] != typ {
				t.Errorf("%T: the saved form has %s %v, want %v", test.live, name, got[name], typ)
			}
			delete(got, name)
		}
		if len(got) != 0 {
			t.Errorf("%T: the saved form has fields of its own: %v", test.live, got)
		}
	}
}

// filler sets every exported field to a value that is not zero.
type filler struct{ n int }

func (f *filler) next() int { f.n++; return f.n }

func (f *filler) value(depth int) vm.Value {
	v := vm.Value{Kind: vm.ValueObject, Int: int64(f.next()), Decimal: 1.5, Bool: true, Text: fmt.Sprint("text", f.next()), Type: "List<Object>", Static: "Object",
		Runtime: "List<String>", Ref: uint64(f.next()), ExplicitScale: true}
	if depth > 0 {
		v.Fields = map[string]vm.Value{"field": f.value(depth - 1)}
		v.SetList([]vm.Value{f.value(depth - 1), {}})
		v.SetSet([]vm.Value{f.value(depth - 1)})
		v.SetMap(map[string]vm.Value{"key": f.value(depth - 1)})
		v.SetMapKeys(map[string]vm.Value{"key": f.value(depth - 1)})
		v.SetMapOrder([]string{"key", "gone"})
	}
	return v
}

func (f *filler) fill(v reflect.Value, depth int) {
	if v.Type() == reflect.TypeOf(vm.Value{}) {
		v.Set(reflect.ValueOf(f.value(2)))
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(fmt.Sprint("s", f.next()))
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(f.next()%100 + 1))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(uint64(f.next()%100 + 1))
	case reflect.Float32, reflect.Float64:
		v.SetFloat(2.25)
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				f.fill(v.Field(i), depth-1)
			}
		}
	case reflect.Pointer:
		if depth > 0 {
			v.Set(reflect.New(v.Type().Elem()))
			f.fill(v.Elem(), depth-1)
		}
	case reflect.Slice:
		if depth > 0 {
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
			f.fill(v.Index(0), depth-1)
		}
	case reflect.Map:
		if depth > 0 {
			key, item := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			f.fill(key, depth-1)
			f.fill(item, depth-1)
			v.Set(reflect.MakeMap(v.Type()))
			v.SetMapIndex(key, item)
		}
	}
}

// Naming a field is not enough: each one has to be copied both ways.
func TestSavedClassKeepsEveryField(t *testing.T) {
	var class vm.Class
	(&filler{}).fill(reflect.ValueOf(&class).Elem(), 7)
	class.SetSavedHeapLineBytes(0) // The cache keeps it outside the class.
	saved := savedclass.SaveClasses([]vm.Class{class})
	for i := range reflect.TypeOf(saved[0]).NumField() {
		if reflect.ValueOf(saved[0]).Field(i).IsZero() {
			t.Errorf("saving loses Class.%s", reflect.TypeOf(saved[0]).Field(i).Name)
		}
	}
	got := savedclass.RestoreClasses(saved)[0]
	for i := range reflect.TypeOf(class).NumField() {
		if field := reflect.TypeOf(class).Field(i); field.IsExported() && !reflect.DeepEqual(reflect.ValueOf(got).Field(i).Interface(), reflect.ValueOf(class).Field(i).Interface()) {
			t.Errorf("Class.%s came back changed", field.Name)
		}
	}
}

func savedClassEntry(t *testing.T, root string) Entry {
	list := vm.List(vm.Int(1), vm.String("two"))
	list.Type, list.Static = "List<Object>", "Object"
	mapped := vm.Map()
	mapped.Type = "Map<String,Object>"
	mapped.Coll.GetMap()["string:a"], mapped.Coll.GetMapKeys()["string:a"] = list, vm.String("a")
	mapped.SetMapOrder(append(mapped.Coll.GetMapOrder(), "string:a"))
	object := vm.Object("Holder")
	object.Fields["items"], object.Fields["none"] = mapped, vm.Null
	scaled := vm.Decimal(1.5)
	scaled.ExplicitScale = true
	entry := currentStartupCacheTestEntry(t, root)
	entry.Runtime.Classes = []vm.Class{{
		Name: "Saved", APIVersion: "62.0", Modifiers: []string{"public"}, FieldOrder: []string{"object", "scaled"},
		Fields:       map[string]vm.Field{"object": {Name: "object", Type: "Object", Value: object, InitialValue: mapped}, "scaled": {Name: "scaled", Type: "Decimal", InitialValue: scaled}},
		StaticFields: map[string]vm.Field{},
		Methods:      map[string]vm.Method{"run": {Name: "run", ClassName: "Saved"}},
	}, {Name: "Empty"}}
	return entry
}

func TestSavedClassesKeepTheirCollections(t *testing.T) {
	for _, candidates := range []map[string][]string{nil, {"project": {"Page.page"}}} {
		root := t.TempDir()
		entry := savedClassEntry(t, root)
		entry.Runtime.PageRegistryCandidates = candidates
		if err := Write(&entry, SubdirTest); err != nil {
			t.Fatal(err)
		}
		got, err := Read(root, SubdirTest)
		if err != nil || got == nil {
			t.Fatalf("read: %v, %v", got, err)
		}
		if !reflect.DeepEqual(got.Runtime.Classes, entry.Runtime.Classes) {
			t.Errorf("candidates %v: classes came back as %#v, want %#v", candidates, got.Runtime.Classes, entry.Runtime.Classes)
		}
		if !reflect.DeepEqual(got.Runtime.PageRegistryCandidates, candidates) {
			t.Errorf("candidates came back as %v, want %v", got.Runtime.PageRegistryCandidates, candidates)
		}
	}
}

func benchmarkClasses() []vm.Class {
	classes := make([]vm.Class, 2000)
	for i := range classes {
		fields, methods := map[string]vm.Field{}, map[string]vm.Method{}
		for j := range 10 {
			name := fmt.Sprintf("field%d", j)
			fields[name] = vm.Field{Name: name, Type: "String", Access: "public", Modifiers: []string{"public"}, InitialValue: vm.String(name)}
			name = fmt.Sprintf("method%d", j)
			methods[name] = vm.Method{Name: name, ClassName: "Bench", ReturnType: "String", Access: "public", Params: []vm.Param{{Name: "a", Type: "String"}}}
		}
		classes[i] = vm.Class{Name: fmt.Sprintf("Bench%d", i), APIVersion: "62.0", Fields: fields, StaticFields: map[string]vm.Field{}, Methods: methods}
	}
	return classes
}

// The conversion is what the saved form costs; gob is what it is part of.
func BenchmarkSavedClasses(b *testing.B) {
	classes := benchmarkClasses()
	saved := savedclass.SaveClasses(classes)
	var data bytes.Buffer
	if err := gob.NewEncoder(&data).Encode(saved); err != nil {
		b.Fatal(err)
	}
	b.Run("save", func(b *testing.B) {
		for b.Loop() {
			savedclass.SaveClasses(classes)
		}
	})
	b.Run("encode", func(b *testing.B) {
		for b.Loop() {
			var out bytes.Buffer
			if err := gob.NewEncoder(&out).Encode(saved); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("decode", func(b *testing.B) {
		for b.Loop() {
			var in []savedclass.Class
			if err := gob.NewDecoder(bytes.NewReader(data.Bytes())).Decode(&in); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("restore", func(b *testing.B) {
		for b.Loop() {
			savedclass.RestoreClasses(saved)
		}
	})
}
