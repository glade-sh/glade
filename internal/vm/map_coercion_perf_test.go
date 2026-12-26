package vm

import (
	"reflect"
	"testing"
)

func TestMapCoercionPreservesBackingWhenOnlyDeclaredTypeChanges(t *testing.T) {
	machine := New(nil)
	value := Map()
	value.Type = "Map<Object,Object>"
	key := mapKey(String("name"))
	value.Coll.GetMap()[key] = String("value")
	value.Coll.GetMapKeys()[key] = String("name")
	value.SetMapOrder([]string{key})

	coerced, err := machine.coerceAssignable("Map<String,String>", value)
	if err != nil {
		t.Fatal(err)
	}
	if coerced.Type != "Map<String,String>" {
		t.Fatalf("coerced type = %q, want Map<String,String>", coerced.Type)
	}
	if !sameMapBacking(coerced.Coll.GetMap(), value.Coll.GetMap()) ||
		!sameMapBacking(coerced.Coll.GetMapKeys(), value.Coll.GetMapKeys()) ||
		!sameSliceBacking(coerced.Coll.GetMapOrder(), value.Coll.GetMapOrder()) {
		t.Fatalf("header-only coercion replaced map backing: before=%#v after=%#v", value, coerced)
	}
}

func TestMapCoercionPreservesExactConcreteSObjectRepresentation(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	value := Map()
	value.Type = "Map<String,Account>"
	key := mapKey(String("account"))
	account := Object("Account")
	account.Static = "SObject"
	account.Runtime = "Account"
	value.Coll.GetMap()[key] = account
	value.Coll.GetMapKeys()[key] = String("account")
	value.SetMapOrder([]string{key})

	coerced, err := machine.coerceAssignable("Map<String,SObject>", value)
	if err != nil {
		t.Fatal(err)
	}
	if coerced.Type != value.Type {
		t.Fatalf("concrete sObject map type = %q, want %q", coerced.Type, value.Type)
	}
	if !sameMapBacking(coerced.Coll.GetMap(), value.Coll.GetMap()) ||
		!sameMapBacking(coerced.Coll.GetMapKeys(), value.Coll.GetMapKeys()) ||
		!sameSliceBacking(coerced.Coll.GetMapOrder(), value.Coll.GetMapOrder()) {
		t.Fatalf("exact coercion replaced map backing: before=%#v after=%#v", value, coerced)
	}
}

func TestMapCoercionFailureLeavesTopLevelRepresentationUnchanged(t *testing.T) {
	machine := New(nil)
	value := Map()
	value.Type = "Map<String,String>"
	validKey := mapKey(String("001000000000001"))
	invalidKey := mapKey(String("not-an-id"))
	value.Coll.GetMap()[validKey] = String("first")
	value.Coll.GetMap()[invalidKey] = String("second")
	value.Coll.GetMapKeys()[validKey] = String("001000000000001")
	value.Coll.GetMapKeys()[invalidKey] = String("not-an-id")
	value.SetMapOrder([]string{validKey, invalidKey})
	before := cloneValuePreserveRefs(value)

	if _, err := machine.coerceAssignable("Map<Id,String>", value); err == nil {
		t.Fatal("map coercion accepted an invalid Id key")
	}
	if !reflect.DeepEqual(value, before) {
		t.Fatalf("failed map coercion changed top-level representation:\nbefore=%#v\nafter=%#v", before, value)
	}
}

func TestMapCoercionPublishesEntryChangesThroughOriginalRepresentation(t *testing.T) {
	machine := New(nil)
	value := Map()
	value.Type = "Map<String,Object>"
	firstKey := mapKey(String("first"))
	secondKey := mapKey(String("second"))
	value.Coll.GetMap()[firstKey] = Decimal(1)
	value.Coll.GetMap()[secondKey] = Decimal(2)
	value.Coll.GetMapKeys()[firstKey] = String("first")
	value.Coll.GetMapKeys()[secondKey] = String("second")
	value.SetMapOrder([]string{firstKey, secondKey})
	beforeKeys := value.Coll.GetMapKeys()
	beforeOrder := value.Coll.GetMapOrder()

	coerced, err := machine.coerceAssignable("Map<String,Integer>", value)
	if err != nil {
		t.Fatal(err)
	}
	if got := coerced.Coll.GetMap()[firstKey]; got.Kind != ValueInt || got.Int != 1 {
		t.Fatalf("first coerced value = %#v, want Integer 1", got)
	}
	if got := coerced.Coll.GetMap()[secondKey]; got.Kind != ValueInt || got.Int != 2 {
		t.Fatalf("second coerced value = %#v, want Integer 2", got)
	}
	if reflect.DeepEqual(coerced.Coll.GetMapKeys(), nil) ||
		!sameMapBacking(coerced.Coll.GetMapKeys(), beforeKeys) ||
		!sameSliceBacking(coerced.Coll.GetMapOrder(), beforeOrder) {
		t.Fatalf("changed coercion split original key/order representation: %#v", coerced)
	}
}

func TestMapCoercionRepairsNonCanonicalStoredKeyRepresentation(t *testing.T) {
	machine := New(nil)
	value := Map()
	value.Type = "Map<Object,Object>"
	rawKey := mapKey(String("actual"))
	value.Coll.GetMap()[rawKey] = String("value")
	value.SetMapKeys(map[string]Value{mapKey(String("stale")): String("stale")})
	value.SetMapOrder([]string{rawKey})

	coerced, err := machine.coerceAssignable("Map<String,String>", value)
	if err != nil {
		t.Fatal(err)
	}
	if len(coerced.Coll.GetMapKeys()) != 1 {
		t.Fatalf("stored keys = %#v, want one canonical key", coerced.Coll.GetMapKeys())
	}
	if got, ok := coerced.Coll.GetMapKeys()[rawKey]; !ok || got.Kind != ValueString || got.Text != "actual" {
		t.Fatalf("canonical stored key = (%#v, %v), want actual", got, ok)
	}
	if coerced.Ref == value.Ref {
		t.Fatal("noncanonical map repair retained an alias ref whose metadata could not be updated coherently")
	}
}

// Coercions can rewrite a retained collection without changing its reference
// or entry count. Compare both accounting modes with their reference walks.
func checkMapCoercionHeap(t *testing.T, machine *VM) {
	t.Helper()
	a, _ := machine.accountedHeap()
	if a == nil {
		t.Fatal("expected tracked map before checking heap")
	}
	if got, want := a.checked+machine.heapOverhead(), machine.currentHeapSizeFullWalk(); got != want {
		t.Fatalf("statement heap = %d, walk = %d", got, want)
	}
	want, _ := machine.sampleHeapSizeFromRoots(nil, false)
	if got := machine.sampleHeapSize(); got != want {
		t.Fatalf("sampled heap = %d, walk = %d", got, want)
	}
}

func TestMapCoercionNestedFailureLeavesEarlierCollectionUnchanged(t *testing.T) {
	machine := New(nil)
	first := List(Decimal(1))
	first.Type = "List<Decimal>"
	failing := List(Decimal(1.5))
	failing.Type = "List<Decimal>"
	value := Map()
	value.Type = "Map<String,List<Decimal>>"
	firstKey := mapKey(String("first"))
	failingKey := mapKey(String("failing"))
	value.Coll.GetMap()[firstKey] = first
	value.Coll.GetMap()[failingKey] = failing
	value.Coll.GetMapKeys()[firstKey] = String("first")
	value.Coll.GetMapKeys()[failingKey] = String("failing")
	value.SetMapOrder([]string{firstKey, failingKey})
	before := cloneValuePreserveRefs(value)
	machine.heapWindow = true
	machine.Globals["map"] = value
	checkMapCoercionHeap(t, machine)

	if _, err := machine.coerceAssignable("Map<String,List<Integer>>", value); err == nil {
		t.Fatal("nested map coercion accepted a non-integral Decimal")
	}
	if !reflect.DeepEqual(value, before) {
		t.Fatalf("failed nested map coercion changed an earlier collection:\nbefore=%#v\nafter=%#v", before, value)
	}
	checkMapCoercionHeap(t, machine)
}

func TestMapCoercionNestedSuccessPreservesAliasIdentity(t *testing.T) {
	machine := New(nil)
	shared := List(Decimal(1))
	shared.Type = "List<Decimal>"
	value := Map()
	value.Type = "Map<String,List<Decimal>>"
	key := mapKey(String("shared"))
	value.Coll.GetMap()[key] = shared
	value.Coll.GetMapKeys()[key] = String("shared")
	value.SetMapOrder([]string{key})

	coerced, err := machine.coerceAssignable("Map<String,List<Integer>>", value)
	if err != nil {
		t.Fatal(err)
	}
	got := coerced.Coll.GetMap()[key]
	if got.Ref != shared.Ref || !sameSliceBacking(got.Coll.GetList(), shared.Coll.GetList()) {
		t.Fatalf("successful nested coercion changed alias identity: shared=%#v coerced=%#v", shared, got)
	}
	if shared.Coll.GetList()[0].Kind != ValueInt || shared.Coll.GetList()[0].Int != 1 {
		t.Fatalf("successful nested coercion did not update shared backing: %#v", shared)
	}
}

func TestMapCoercionNestedSuccessKeepsSiblingMapAliasCoherent(t *testing.T) {
	machine := New(nil)
	nested := Map()
	nested.Type = "Map<Object,Object>"
	oldKeyValue := Decimal(1)
	oldKey := mapKey(oldKeyValue)
	nested.Coll.GetMap()[oldKey] = Decimal(2)
	nested.Coll.GetMapKeys()[oldKey] = oldKeyValue
	nested.SetMapOrder([]string{oldKey})
	sibling := nested

	value := Map()
	value.Type = "Map<String,Map<Object,Object>>"
	outerKey := mapKey(String("nested"))
	value.Coll.GetMap()[outerKey] = nested
	value.Coll.GetMapKeys()[outerKey] = String("nested")
	value.SetMapOrder([]string{outerKey})

	machine.heapWindow = true
	machine.Globals["map"] = value
	machine.Globals["sibling"] = sibling
	checkMapCoercionHeap(t, machine)
	coerced, err := machine.coerceAssignable("Map<String,Map<Integer,Integer>>", value)
	if err != nil {
		t.Fatal(err)
	}
	checkMapCoercionHeap(t, machine)
	got := coerced.Coll.GetMap()[outerKey]
	newKey := mapKey(Int(1))
	if got.Ref != sibling.Ref {
		t.Fatalf("nested map ref = %d, want sibling ref %d", got.Ref, sibling.Ref)
	}
	if !sameMapBacking(got.Coll.GetMap(), sibling.Coll.GetMap()) ||
		!sameMapBacking(got.Coll.GetMapKeys(), sibling.Coll.GetMapKeys()) ||
		!sameSliceBacking(got.Coll.GetMapOrder(), sibling.Coll.GetMapOrder()) {
		t.Fatalf("successful coercion split sibling representation:\ngot=%#v\nsibling=%#v", got, sibling)
	}
	if len(sibling.Coll.GetMapOrder()) != 1 || sibling.Coll.GetMapOrder()[0] != newKey {
		t.Fatalf("sibling order = %#v, want [%q]", sibling.Coll.GetMapOrder(), newKey)
	}
	if key := sibling.Coll.GetMapKeys()[newKey]; key.Kind != ValueInt || key.Int != 1 {
		t.Fatalf("sibling stored key = %#v, want Integer 1", key)
	}
	if item := sibling.Coll.GetMap()[newKey]; item.Kind != ValueInt || item.Int != 2 {
		t.Fatalf("sibling lookup = %#v, want Integer 2", item)
	}
	if lookupKey := machine.mapLookupKey(sibling, Int(1)); lookupKey != newKey {
		t.Fatalf("sibling runtime lookup key = %q, want %q", lookupKey, newKey)
	}
	if _, ok := sibling.Coll.GetMap()[oldKey]; ok {
		t.Fatalf("sibling retained old key %q: %#v", oldKey, sibling)
	}
}

func TestMapCoercionDetachesFromSiblingWithNilStoredKeys(t *testing.T) {
	machine := New(nil)
	nested := Map()
	nested.Type = "Map<String,Object>"
	key := mapKey(String("value"))
	nested.Coll.GetMap()[key] = Decimal(2)
	nested.SetMapKeys(nil)
	nested.SetMapOrder(nil)
	sibling := nested

	coerced, err := machine.coerceAssignable("Map<String,Integer>", nested)
	if err != nil {
		t.Fatal(err)
	}
	if coerced.Ref == sibling.Ref {
		t.Fatal("coercion retained sibling ref with nil alias metadata")
	}
	if sibling.Coll.GetMapKeys() != nil || sibling.Coll.GetMapOrder() != nil {
		t.Fatalf("sibling metadata changed: %#v", sibling)
	}
	if item := sibling.Coll.GetMap()[key]; item.Kind != ValueDecimal || item.Decimal != 2 {
		t.Fatalf("sibling value changed: %#v", item)
	}
	if stored := coerced.Coll.GetMapKeys()[key]; stored.Kind != ValueString || stored.Text != "value" {
		t.Fatalf("coerced stored key = %#v, want String value", stored)
	}
	if item := coerced.Coll.GetMap()[key]; item.Kind != ValueInt || item.Int != 2 {
		t.Fatalf("coerced value = %#v, want Integer 2", item)
	}
}

func TestMapCoercionDetachesFromSiblingWithIncompleteOrder(t *testing.T) {
	machine := New(nil)
	nested := Map()
	nested.Type = "Map<String,Object>"
	key := mapKey(String("value"))
	nested.Coll.GetMap()[key] = Decimal(2)
	nested.Coll.GetMapKeys()[key] = String("value")
	nested.SetMapOrder([]string{})
	sibling := nested

	coerced, err := machine.coerceAssignable("Map<String,Integer>", nested)
	if err != nil {
		t.Fatal(err)
	}
	if coerced.Ref == sibling.Ref {
		t.Fatal("coercion retained sibling ref with incomplete alias order")
	}
	if len(sibling.Coll.GetMapOrder()) != 0 || sibling.Coll.GetMap()[key].Kind != ValueDecimal {
		t.Fatalf("sibling representation changed: %#v", sibling)
	}
	if len(coerced.Coll.GetMapOrder()) != 1 || coerced.Coll.GetMapOrder()[0] != key {
		t.Fatalf("coerced order = %#v, want [%q]", coerced.Coll.GetMapOrder(), key)
	}
	if item := coerced.Coll.GetMap()[key]; item.Kind != ValueInt || item.Int != 2 {
		t.Fatalf("coerced value = %#v, want Integer 2", item)
	}
}

func TestMapCoercionKeepsCanonicalEmptyMapAlias(t *testing.T) {
	machine := New(nil)
	value := typedMap("Map<String,String>")
	sibling := value

	coerced, err := machine.coerceAssignable("Map<String,Object>", value)
	if err != nil {
		t.Fatal(err)
	}
	if coerced.Ref != sibling.Ref {
		t.Fatalf("empty canonical map ref = %d, want sibling ref %d", coerced.Ref, sibling.Ref)
	}
	if !sameMapBacking(coerced.Coll.GetMap(), sibling.Coll.GetMap()) || !sameMapBacking(coerced.Coll.GetMapKeys(), sibling.Coll.GetMapKeys()) {
		t.Fatalf("empty canonical map detached backing:\ncoerced=%#v\nsibling=%#v", coerced, sibling)
	}
}

func TestMapCoercionNestedMapFailureRestoresEarlierBacking(t *testing.T) {
	machine := New(nil)
	first := Map()
	first.Type = "Map<String,Object>"
	firstValueKey := mapKey(String("value"))
	first.Coll.GetMap()[firstValueKey] = Decimal(1)
	first.Coll.GetMapKeys()[firstValueKey] = String("value")
	first.SetMapOrder([]string{firstValueKey})
	failing := Map()
	failing.Type = "Map<String,Object>"
	failingValueKey := mapKey(String("value"))
	failing.Coll.GetMap()[failingValueKey] = Decimal(1.5)
	failing.Coll.GetMapKeys()[failingValueKey] = String("value")
	failing.SetMapOrder([]string{failingValueKey})

	value := Map()
	value.Type = "Map<String,Map<String,Object>>"
	firstKey := mapKey(String("first"))
	failingKey := mapKey(String("failing"))
	value.Coll.GetMap()[firstKey] = first
	value.Coll.GetMap()[failingKey] = failing
	value.Coll.GetMapKeys()[firstKey] = String("first")
	value.Coll.GetMapKeys()[failingKey] = String("failing")
	value.SetMapOrder([]string{firstKey, failingKey})
	before := cloneValuePreserveRefs(value)

	if _, err := machine.coerceAssignable("Map<String,Map<String,Integer>>", value); err == nil {
		t.Fatal("nested map coercion accepted a non-integral Decimal")
	}
	if !reflect.DeepEqual(value, before) {
		t.Fatalf("failed nested map coercion changed an earlier map:\nbefore=%#v\nafter=%#v", before, value)
	}
	if !sameMapBacking(value.Coll.GetMap()[firstKey].Coll.GetMap(), first.Coll.GetMap()) {
		t.Fatal("rollback replaced the earlier nested map backing")
	}
}

func TestMapCoercionNestedFailureRestoresEarlierMapOrder(t *testing.T) {
	machine := New(nil)
	first := Map()
	first.Type = "Map<Object,Object>"
	staleKey := mapKey(String("stale"))
	canonicalKey := mapKey(String("canonical"))
	first.Coll.GetMap()[staleKey] = Decimal(1)
	first.Coll.GetMapKeys()[staleKey] = String("canonical")
	first.SetMapOrder([]string{staleKey})
	failing := Map()
	failing.Type = "Map<Object,Object>"
	failingKey := mapKey(String("value"))
	failing.Coll.GetMap()[failingKey] = Decimal(1.5)
	failing.Coll.GetMapKeys()[failingKey] = String("value")
	failing.SetMapOrder([]string{failingKey})

	value := Map()
	value.Type = "Map<String,Map<Object,Object>>"
	firstKey := mapKey(String("first"))
	secondKey := mapKey(String("failing"))
	value.Coll.GetMap()[firstKey] = first
	value.Coll.GetMap()[secondKey] = failing
	value.Coll.GetMapKeys()[firstKey] = String("first")
	value.Coll.GetMapKeys()[secondKey] = String("failing")
	value.SetMapOrder([]string{firstKey, secondKey})
	before := cloneValuePreserveRefs(value)

	if _, err := machine.coerceAssignable("Map<String,Map<String,Integer>>", value); err == nil {
		t.Fatal("nested map coercion accepted a non-integral Decimal")
	}
	if !reflect.DeepEqual(value, before) {
		t.Fatalf("failed nested map coercion changed map ordering metadata:\nbefore=%#v\nafter=%#v", before, value)
	}
	if got := value.Coll.GetMap()[firstKey].Coll.GetMapOrder(); len(got) != 1 || got[0] != staleKey {
		t.Fatalf("rollback order = %#v, want [%q]; converted key was %q", got, staleKey, canonicalKey)
	}
}

func TestCoercionGraphRollbackRestoresNestedObjectBranches(t *testing.T) {
	values := List(String("before"))
	nested := Map()
	nested.Type = "Map<String,String>"
	nestedKey := mapKey(String("state"))
	nested.Coll.GetMap()[nestedKey] = String("before")
	nested.Coll.GetMapKeys()[nestedKey] = String("state")
	nested.SetMapOrder([]string{nestedKey})
	envelope := Object("Envelope")
	envelope.Fields["values"] = values
	envelope.Fields["nested"] = nested
	root := Map()
	root.Type = "Map<String,Object>"
	rootKey := mapKey(String("root"))
	root.Coll.GetMap()[rootKey] = envelope
	root.Coll.GetMapKeys()[rootKey] = String("root")
	root.SetMapOrder([]string{rootKey})
	before := cloneValuePreserveRefs(root)

	rollback := captureCoercionMapBranches(root, root.Coll.GetMapOrder())
	values.Coll.GetList()[0] = String("after")
	envelope.Fields["added"] = String("after")
	nested.Coll.GetMap()[nestedKey] = String("after")
	rollback.restore()

	if !reflect.DeepEqual(root, before) {
		t.Fatalf("rollback did not restore nested object graph:\nbefore=%#v\nafter=%#v", before, root)
	}
	if !sameSliceBacking(root.Coll.GetMap()[rootKey].Fields["values"].Coll.GetList(), values.Coll.GetList()) ||
		!sameMapBacking(root.Coll.GetMap()[rootKey].Fields["nested"].Coll.GetMap(), nested.Coll.GetMap()) {
		t.Fatal("rollback replaced nested collection identity")
	}
}
