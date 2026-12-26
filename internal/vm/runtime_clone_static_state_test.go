package vm

import "testing"

func TestCloneRuntimeIsolatesNestedStaticStateAcrossClassAliases(t *testing.T) {
	value := Object("StaticState")
	node := Object("StaticNode")
	node.Fields["labels"] = Set(String("value"))
	value.Fields["items"] = List(node)

	initial := Map()
	initialEntry := Map()
	initialEntry.Coll.GetMap()[mapKey(String("leaf"))] = String("initial")
	initialEntry.Coll.GetMapKeys()[mapKey(String("leaf"))] = String("leaf")
	initialEntry.SetMapOrder(append(initialEntry.Coll.GetMapOrder(), mapKey(String("leaf"))))
	initial.Coll.GetMap()[mapKey(String("seed"))] = List(initialEntry)
	initial.Coll.GetMapKeys()[mapKey(String("seed"))] = String("seed")
	initial.SetMapOrder(append(initial.Coll.GetMapOrder(), mapKey(String("seed"))))

	template := New(nil)
	if err := template.RegisterClass(Class{
		Name:      "StaticRegistry",
		Namespace: "pkg",
		StaticFields: map[string]Field{
			"State": {
				Name:         "State",
				Type:         "StaticState",
				Static:       true,
				Value:        value,
				InitialValue: initial,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	templateClass := template.Classes["StaticRegistry"]
	templateField := templateClass.StaticFields["State"]
	templateField.Value = value
	templateField.InitialValue = initial
	templateClass.StaticFields["State"] = templateField
	template.Classes["StaticRegistry"] = templateClass
	template.FreezeClassLookup()
	first := template.CloneRuntime(nil)
	second := template.CloneRuntime(nil)

	firstClass := first.Classes["StaticRegistry"]
	firstField := firstClass.StaticFields["State"]
	firstValue := firstField.Value
	firstItems := firstValue.Fields["items"]
	firstNode := firstItems.Coll.GetList()[0]
	firstLabels := firstNode.Fields["labels"]
	firstLabels.Coll.GetSet()[0] = String("changed-value")
	firstNode.Fields["labels"] = firstLabels
	firstItems.Coll.GetList()[0] = firstNode
	firstValue.Fields["items"] = firstItems
	firstField.Value = firstValue

	firstInitial := firstField.InitialValue
	firstInitialList := firstInitial.Coll.GetMap()[mapKey(String("seed"))]
	firstInitialEntry := firstInitialList.Coll.GetList()[0]
	firstInitialEntry.Coll.GetMap()[mapKey(String("leaf"))] = String("changed-initial")
	firstInitialList.Coll.GetList()[0] = firstInitialEntry
	firstInitial.Coll.GetMap()[mapKey(String("seed"))] = firstInitialList
	firstInitial.Coll.GetMapKeys()[mapKey(String("seed"))] = String("changed-seed-key")
	firstInitial.Coll.GetMapOrder()[0] = "changed-order"
	firstField.InitialValue = firstInitial
	firstClass.StaticFields["State"] = firstField
	first.Classes["StaticRegistry"] = firstClass

	aliasField := first.Classes["pkg.StaticRegistry"].StaticFields["State"]
	if got := aliasField.Value.Fields["items"].Coll.GetList()[0].Fields["labels"].Coll.GetSet()[0].Text; got != "changed-value" {
		t.Fatalf("clone class alias value = %q, want changed-value", got)
	}
	if got := aliasField.InitialValue.Coll.GetMap()[mapKey(String("seed"))].Coll.GetList()[0].Coll.GetMap()[mapKey(String("leaf"))].Text; got != "changed-initial" {
		t.Fatalf("clone class alias initial value = %q, want changed-initial", got)
	}

	assertNestedStaticStateUnchanged(t, "template short alias", template.Classes["StaticRegistry"])
	assertNestedStaticStateUnchanged(t, "template qualified alias", template.Classes["pkg.StaticRegistry"])
	assertNestedStaticStateUnchanged(t, "sibling short alias", second.Classes["StaticRegistry"])
	assertNestedStaticStateUnchanged(t, "sibling qualified alias", second.Classes["pkg.StaticRegistry"])
}

func assertNestedStaticStateUnchanged(t *testing.T, name string, class Class) {
	t.Helper()
	field := class.StaticFields["State"]
	if got := field.Value.Fields["items"].Coll.GetList()[0].Fields["labels"].Coll.GetSet()[0].Text; got != "value" {
		t.Fatalf("%s nested static value = %q, want value", name, got)
	}
	seedKey := mapKey(String("seed"))
	leafKey := mapKey(String("leaf"))
	if got := field.InitialValue.Coll.GetMap()[seedKey].Coll.GetList()[0].Coll.GetMap()[leafKey].Text; got != "initial" {
		t.Fatalf("%s nested static initial value = %q, want initial", name, got)
	}
	if got := field.InitialValue.Coll.GetMapKeys()[seedKey].Text; got != "seed" {
		t.Fatalf("%s static initial map key = %q, want seed", name, got)
	}
	if got := field.InitialValue.Coll.GetMapOrder()[0]; got != seedKey {
		t.Fatalf("%s static initial map order = %q, want %q", name, got, seedKey)
	}
}
