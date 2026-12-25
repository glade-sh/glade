package vm

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func queuedForOrder(values ...Value) *heapVisitSet {
	seen := newHeapVisitSet()
	seen.nativeValues = true
	for i, value := range values {
		seen.queue = append(seen.queue, heapQueued{value: value, name: string(rune('z' - i))})
	}
	return seen
}

// Only kinds that neither give nor take a counted text go without an order.
func TestHeapReadingOrdersAllButListedKinds(t *testing.T) {
	texts := map[string]Value{
		"name": String("Industry"), "label": String("Industry label"), "labelPlural": String("Industries"), "value": String("Banking"),
		"keyPrefix": String("001"), "relationshipName": String("Owner"), "compoundFieldName": String("Name"),
		"associateEntityType": String("Share"), "associateParentEntity": String("Account"), "implementsInterfaces": String("One"),
	}
	platform := func(typ string) Value {
		value := Object(typ)
		value.Fields = maps.Clone(texts)
		return value
	}
	free := []string{"Schema.SObjectType", "Schema.SObjectField", "Schema.PicklistEntry", "Schema.DescribeSObjectResult", "Schema.DescribeFieldResult"}
	for _, typ := range free {
		if !queuedForOrder(platform(typ), platform(typ)).orderFree(0) {
			t.Errorf("%s is ordered", typ)
		}
		// The size is the same whether or not something counted its texts, and
		// pricing it counts and queues nothing.
		alone := queuedForOrder()
		size, ok := nativeDescribeSize(platform(typ), alone)
		if !ok || alone.size() != 0 || len(alone.queue) != 0 {
			t.Errorf("%s: known %t, counted %d, queued %d", typ, ok, alone.size(), len(alone.queue))
		}
		counted := queuedForOrder()
		counted.sampleStrings = true
		for _, text := range texts {
			approxValueSizeSeen(text, counted)
		}
		if got, _ := nativeDescribeSize(platform(typ), counted); got != size {
			t.Errorf("%s costs %d after its texts were counted, %d before", typ, got, size)
		}
	}
	for _, typ := range free[3:] {
		seen := queuedForOrder(platform(typ), platform(typ))
		seen.describeReads = &heapDescribeRead{text: "Industry"}
		if seen.orderFree(0) {
			t.Errorf("%s that can share the text of an answer is not ordered", typ)
		}
	}
	instance := platform("Schema.SObjectField")
	instance.classInstance = true
	for name, value := range map[string]Value{
		"record": Object("Account"), "list": List(), "set": Set(), "map": Map(), "class": instance,
		"another describe type": platform("Schema.ChildRelationship"), "a type nobody listed": platform("Schema.Unknown"),
	} {
		if queuedForOrder(platform("Schema.SObjectField"), value).orderFree(0) {
			t.Errorf("%s is not ordered", name)
		}
		if !queuedForOrder(value, platform("Schema.SObjectField"), platform("Schema.SObjectType")).orderFree(1) {
			t.Errorf("%s before the values in question orders them", name)
		}
	}

	// No other type of the platform's catalog goes without an order.
	schema, listed := 0, 0
	for _, symbol := range generatedPlatformTypeIndexCache.Get(buildGeneratedPlatformTypeIndex).view {
		typ := generatedPlatformRuntimeName(symbol)
		if strings.HasPrefix(typ, "Schema.") {
			schema++
		}
		if slices.Contains(free, typ) {
			listed++
		} else if queuedForOrder(platform("Schema.SObjectField"), platform(typ)).orderFree(0) {
			t.Errorf("%s of the catalog is not ordered", typ)
		}
	}
	if schema < 20 || listed < len(free) {
		t.Errorf("the catalog has %d Schema types and %d of the %d listed ones", schema, listed, len(free))
	}

	names := func(seen *heapVisitSet) string {
		seen.sortQueued(0)
		var out strings.Builder
		for _, queued := range seen.queue {
			out.WriteString(queued.name)
		}
		return out.String()
	}
	token, record := platform("Schema.SObjectField"), Object("Account")
	if got := names(queuedForOrder(token, token, token)); got != "zyx" {
		t.Errorf("tokens were put in order: %s", got)
	}
	if got := names(queuedForOrder(token, record, token)); got != "xyz" {
		t.Errorf("a record among tokens: %s, want a fixed order", got)
	}
	all := queuedForOrder(token, token, token)
	all.sortAll = true
	if got := names(all); got != "xyz" {
		t.Errorf("a verified reading did not order: %s", got)
	}
}
