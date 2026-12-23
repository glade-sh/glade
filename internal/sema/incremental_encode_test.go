package sema

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// Every field of a diagnostic has to survive the encoding, also one that JSON
// leaves out and a pointer to a zero value.
func TestIncrementalStateKeepsWholeDiagnostics(t *testing.T) {
	var fill func(v reflect.Value, zeroPointers bool)
	fill = func(v reflect.Value, zeroPointers bool) {
		switch v.Kind() {
		case reflect.String:
			v.SetString("text")
		case reflect.Bool:
			v.SetBool(true)
		case reflect.Int:
			v.SetInt(7)
		case reflect.Pointer:
			v.Set(reflect.New(v.Type().Elem()))
			if !zeroPointers {
				fill(v.Elem(), false)
			}
		case reflect.Struct:
			for i := range v.NumField() {
				if !v.Type().Field(i).IsExported() {
					t.Fatalf("%s.%s is not exported: the encoding would lose it", v.Type(), v.Type().Field(i).Name)
				}
				fill(v.Field(i), zeroPointers)
			}
		default:
			t.Fatalf("a diagnostic holds a %s; teach the encoding and this test about it", v.Type())
		}
	}
	var full, zero diagnostic.Diagnostic
	fill(reflect.ValueOf(&full).Elem(), false)
	fill(reflect.ValueOf(&zero).Elem(), true)
	state := NewIncrementalState()
	state.prev = &incrementalSnapshot{
		optionsFP: "options", typeDigests: make([][32]byte, 3), typeDiags: [][]diagnostic.Diagnostic{{full, zero, {}}, nil, nil},
		typeHydration: []*semaTypeHydration{{typeIndex: 0}, nil, {typeIndex: 2, worker: 3, round: 1, yes: map[string]struct{}{"a": {}, "b": {}}, self: map[string]struct{}{"b": {}}}},
		ever:          map[string]struct{}{"b": {}, "c": {}},
	}
	state.prev.indexDigest[5] = 9
	state.prev.typeDigests[1][31] = 200
	got := DecodeIncrementalState(state.Encode())
	if got.prev == nil {
		t.Fatal("the state did not decode")
	}
	if !reflect.DeepEqual(got.prev, state.prev) {
		t.Fatalf("decoded\n %+v\nwant\n %+v", got.prev, state.prev)
	}
}

func TestIncrementalStateRejectsDamagedData(t *testing.T) {
	state := NewIncrementalState()
	if state.Encode() != nil {
		t.Fatal("an empty state encodes to something")
	}
	state.prev = &incrementalSnapshot{typeDigests: make([][32]byte, 1), typeDiags: make([][]diagnostic.Diagnostic, 1),
		typeHydration: []*semaTypeHydration{{no: map[string]struct{}{"name": {}}}}, ever: map[string]struct{}{}}
	data := state.Encode()
	for _, damaged := range [][]byte{nil, {}, []byte("no gob"), data[:len(data)/2]} {
		if got := DecodeIncrementalState(damaged); got == nil || got.prev != nil {
			t.Errorf("%d damaged bytes gave a state to continue from", len(damaged))
		}
	}
	if DecodeIncrementalState(data).prev == nil {
		t.Error("the undamaged data did not decode")
	}
}
