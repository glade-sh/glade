package storage

import (
	"reflect"
	"testing"
)

func TestSQLiteRecordEqualMatchesPersistedComparison(t *testing.T) {
	base := Record{ID: "key", Object: "Example", Fields: map[string]Value{"Name": StringValue("name")}}
	check := func(t *testing.T, a, b Record) {
		t.Helper()
		want := sqliteValueEqual(a, b)
		if got := sqliteRecordEqual(a, b); got != want {
			t.Fatalf("record equality = %v, want %v", got, want)
		}
	}

	// Change each stored Value member independently, including members other
	// than the payload indicated by Kind. SQLite persists all of them.
	for field := range reflect.TypeFor[Value]().Fields() {
		t.Run(field.Name, func(t *testing.T) {
			changed := base.Clone()
			v := changed.Fields["Name"]
			setFingerprintTestValue(t, reflect.ValueOf(&v).Elem().FieldByIndex(field.Index))
			changed.Fields["Name"] = v
			check(t, base, changed)
			check(t, changed, changed.Clone())
		})
	}

	cases := []Record{
		base, base.Clone(), {}, {Fields: map[string]Value{}},
		{Fields: map[string]Value{"Other": StringValue("name")}},
		{System: SystemFields{IsDeleted: true}}, {System: SystemFields{HiddenFromSOQL: true}},
		{Fields: map[string]Value{"List": {Kind: ValueList, List: []Value{StringValue("item")}}}},
		{ExplicitNulls: map[string]bool{"Name": true}}, {Children: map[string][]Record{"Rows": {base}}},
		{ID: ID("\xff")}, {ID: ID("\xfe")}, {ReadOnlyChildLookup: "Transient"},
	}
	for i, a := range cases {
		for j, b := range cases {
			if got, want := sqliteRecordEqual(a, b), sqliteValueEqual(a, b); got != want {
				t.Fatalf("case pair (%d,%d) equality = %v, want %v", i, j, got, want)
			}
		}
	}

	t.Run("allocations", func(t *testing.T) {
		const id ID = "key"
		row := Record{ID: id, Object: "Example", Fields: map[string]Value{"Name": StringValue("name")}}
		before := ObjectState{Records: map[ID]Record{id: row}}
		after := ObjectState{Records: map[ID]Record{id: row.Clone()}}
		allocs := testing.AllocsPerRun(100, func() {
			if !before.sqliteRecordsEqual(after) {
				t.Fatal("detached scalar records should compare equal")
			}
		})
		if allocs != 0 {
			t.Fatalf("equal detached scalar records allocated %.2f times per comparison, want zero", allocs)
		}
	})
}
