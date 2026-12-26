package vm

import (
	"fmt"
	"reflect"
	"testing"
)

// Each record owns a two-level object tree, as when callers apply DML
// options per row. A trigger chunk publishes into a longer caller list.
func nestedDMLRows() ([]Value, []dmlScopeAliasMutation, []*Value) {
	rows, changes := dmlIndependentRows(401)
	targets := make([]*Value, 200)
	for i := range rows {
		child := Object("Branch")
		child.Fields["enabled"] = Bool(true)
		parent := Object("Envelope")
		parent.Fields["child"] = child
		rows[i].Fields["nested"] = parent
		changes[i].updated.Fields["nested"] = parent
		if i < len(targets) {
			targets[i] = &rows[i]
		}
	}
	return rows, changes[:len(targets)], targets
}

func TestDMLListAliasesIndependentNestedValues(t *testing.T) {
	rows, changes, targets := nestedDMLRows()
	list := List(rows...)
	scope := map[string]Value{"rows": list, "alias": list, "first": rows[0]}
	index := prepareDMLListAliases(scope, targets)
	if index == nil {
		t.Fatal("independent nested fields force per-row recursive scans")
	}
	want := cloneDMLScopeAliasBatchScope(scope)
	fast, slow := New(nil), New(nil)
	for _, change := range changes {
		slow.propagateAliasSnapshotToScope(want, change.previous, change.updated)
		fast.propagateScopeAlias(scope, change.previous, change.updated, nil, index)
	}
	if !reflect.DeepEqual(scope, want) {
		t.Fatal("direct publication differs from recursive publication")
	}
}

func TestDMLListAliasesNestedFallback(t *testing.T) {
	for _, shape := range []string{"nested target", "target contains peer", "cycle", "deep", "wide", "list", "duplicate", "second list"} {
		t.Run(shape, func(t *testing.T) {
			rows, _, targets := nestedDMLRows()
			root := List(rows...)
			scope := map[string]Value{"rows": root}
			leaf := root.Coll.GetList()[400].Fields["nested"].Fields["child"]
			switch shape {
			case "nested target":
				leaf.Fields["peer"] = rows[0]
			case "target contains peer":
				target := Object("Account")
				target.Ref = targets[0].Ref
				target.Fields["peer"] = rows[1]
				targets[0] = &target
			case "cycle":
				leaf.Fields["self"] = leaf
			case "deep":
				leaf.Fields["third"] = Object("Other")
			case "wide":
				for i := range 64 {
					leaf.Fields[fmt.Sprint(i)] = Bool(true)
				}
			case "list":
				leaf.Fields["children"] = List(rows[1])
			case "duplicate":
				root.Coll.GetList()[400] = rows[1]
			case "second list":
				scope["other"] = List(rows...)
			}
			if prepareDMLListAliases(scope, targets) != nil {
				t.Fatal("unsafe caller indexed")
			}
		})
	}
}

func TestDMLListAliasesNestedSlotView(t *testing.T) {
	rows, changes, targets := nestedDMLRows()
	rows[0].inventoryDisplayName = 1
	for i := range rows {
		rows[i].Fields["options"] = newDatabaseDMLOptions()
	}
	list := List(rows...)
	index := prepareDMLListAliases(map[string]Value{"rows": list}, targets)
	if index == nil {
		t.Fatal("independent options rejected")
	}
	previous, updated := changes[0].previous, changes[0].updated
	shifted := list
	shifted.SetList(list.Coll.GetList()[1:])
	if handled, _ := index.replace(shifted, previous, updated); handled {
		t.Fatal("index reused with a different list slice")
	}
	rows[0].Static = "Case"
	if handled, _ := index.replace(list, previous, updated); handled {
		t.Fatal("changed slot type bypassed recursive publication")
	}
	rows[0].Static = ""
	if handled, changed := index.replace(list, previous, updated); !handled || !changed || rows[0].inventoryDisplayName != 1 {
		t.Fatal("publication lost the slot's display spelling")
	}
}

func BenchmarkDMLNestedRowPublication(b *testing.B) {
	for _, mode := range []string{"recursive", "prepared"} {
		b.Run(mode, func(b *testing.B) {
			rows, mutations, targets := nestedDMLRows()
			m := New(nil)
			m.Globals = map[string]Value{"rows": List(rows...)}
			b.ReportAllocs()
			for b.Loop() {
				var index *dmlListAliases
				if mode == "prepared" {
					index = prepareDMLListAliases(m.Globals, targets)
				}
				for _, change := range mutations {
					m.propagateScopeAlias(m.Globals, change.previous, change.updated, nil, index)
				}
				if m.Globals["rows"].Coll.GetList()[199].Fields["Id"].Text != "id-199" {
					b.Fatal("missing updated row")
				}
			}
		})
	}
}
