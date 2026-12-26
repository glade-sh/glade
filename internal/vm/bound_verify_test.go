package vm

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

// A write that has to convert a list stores a copy. The check of kept writes makes
// one and the interpreter another; the tier must not keep the list itself.
func TestWriteCheckTellsACopyFromTheListItself(t *testing.T) {
	stops := func(source, kept, written []Value) (stopped bool) {
		defer func() { stopped = recover() != nil }()
		as := func(list []Value) *Value {
			return &Value{Kind: ValueList, Type: "List<String>", Ref: 7, Coll: NewColl(Coll{List: list})}
		}
		verifyWritten("write", as(source), as(kept), as(written), nil)
		return false
	}
	source := []Value{String("a"), String("b")}
	copied := func() []Value { return append([]Value(nil), source...) }
	other := []Value{String("a"), String("c")}
	for _, c := range []struct {
		name          string
		kept, written []Value
		stop          bool
	}{
		{"both store the list", source, source, false},
		{"both store a copy", copied(), copied(), false},
		{"the tier keeps the list", source, copied(), true},
		{"the interpreter keeps the list", copied(), source, true},
		{"the copies differ", copied(), other, true},
		{"a copy is shorter", copied(), copied()[:1], true},
	} {
		if got := stops(source, c.kept, c.written); got != c.stop {
			t.Errorf("%s: stopped %v, want %v", c.name, got, c.stop)
		}
	}
}

// The same for a Date, which is an object with one field.
func TestWriteCheckTellsACopyFromTheDateItself(t *testing.T) {
	date := func(ref uint64, text string) *Value {
		return &Value{Kind: ValueObject, Type: "Date", Ref: ref, Fields: map[string]Value{"value": String(text)}}
	}
	stops := func(source, kept, written *Value) (stopped bool) {
		defer func() { stopped = recover() != nil }()
		verifyWritten("write", source, kept, written, nil)
		return false
	}
	source := date(7, "2020-01-02")
	for _, c := range []struct {
		name          string
		kept, written *Value
		stop          bool
	}{
		{"both store the date", source, source, false},
		{"both store a copy", date(8, "2020-01-02"), date(9, "2020-01-02"), false},
		{"the tier keeps the date", source, date(9, "2020-01-02"), true},
		{"the interpreter keeps the date", date(8, "2020-01-02"), source, true},
		{"the copies differ", date(8, "2020-01-02"), date(9, "2020-01-03"), true},
	} {
		if got := stops(source, c.kept, c.written); got != c.stop {
			t.Errorf("%s: stopped %v, want %v", c.name, got, c.stop)
		}
	}
}

// The same for a global describe map: a typed variable gets a view of its own,
// with another number and the same entries.
func TestWriteCheckTellsAViewFromTheMapItself(t *testing.T) {
	entries := map[string]Value{"string:account": String("a"), "string:contact": String("b")}
	order := []string{"string:account", "string:contact"}
	ordered := func(ref uint64, entries map[string]Value, order ...string) *Value {
		return &Value{Kind: ValueMap, Type: "Map<String,Schema.SObjectType>", Ref: ref, Coll: NewColl(Coll{Map: entries, MapOrder: order})}
	}
	same := func(ref uint64, entries map[string]Value) *Value { return ordered(ref, entries, order...) }
	stops := func(source, kept, written *Value) (stopped bool) {
		defer func() { stopped = recover() != nil }()
		verifyWritten("write", source, kept, written, nil)
		return false
	}
	source := same(7, entries)
	other := map[string]Value{"string:account": String("a"), "string:contact": String("c")}
	for _, c := range []struct {
		name          string
		kept, written *Value
		stop          bool
	}{
		{"both store the map", source, source, false},
		{"both store a view", same(8, entries), same(9, entries), false},
		{"both store a copy", same(8, maps.Clone(entries)), same(9, maps.Clone(entries)), false},
		{"the tier keeps the map", source, same(9, entries), true},
		{"the interpreter keeps the map", same(8, entries), source, true},
		{"the tier stores a copy, the interpreter a view", same(8, maps.Clone(entries)), same(9, entries), true},
		{"the tier stores a view, the interpreter a copy", same(8, entries), same(9, maps.Clone(entries)), true},
		{"the keys have another order", same(8, entries), ordered(9, entries, order[1], order[0]), true},
		{"one has no order", same(8, entries), ordered(9, entries), true},
		{"the views differ", same(8, entries), same(9, other), true},
		{"one entry is missing", same(8, entries), same(9, map[string]Value{"string:account": String("a")}), true},
	} {
		if got := stops(source, c.kept, c.written); got != c.stop {
			t.Errorf("%s: stopped %v, want %v", c.name, got, c.stop)
		}
	}
}

// A package that notes the faults goes on after one, and gets each place once.
func TestBoundFaultsCanBeNoted(t *testing.T) {
	defer SetBoundFaultsNoted(true)()
	a, b := String("a"), String("b")
	noted := SharedCollectionFaultsIn(func() {
		verifySame("name one", &a, &b, nil)
		verifySame("name one", &b, &a, nil)
		verifySame("name two", &a, &a, errors.New("gone"))
		verifySame("name three", &a, &a, nil)
	})
	if len(noted) != 2 || !strings.HasPrefix(noted[0], "bound tier: name one was ") || !strings.HasPrefix(noted[1], "bound tier: name two was ") {
		t.Errorf("noted %q", noted)
	}
}
