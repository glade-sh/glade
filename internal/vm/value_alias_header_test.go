package vm

import (
	"reflect"
	"testing"
)

func TestValueSameHeaderAndBacking(t *testing.T) {
	base := Object("Account")
	base.Ref = 41
	base.Fields["Name"] = String("before")
	base.soqlProjection = &soqlProjectionMetadata{}

	if !valueSameHeaderAndBacking(base, base) {
		t.Fatal("identical values should have the same header and backing")
	}

	changed := base
	changed.Fields = map[string]Value{"Name": String("before")}
	if valueSameHeaderAndBacking(base, changed) {
		t.Fatal("different Fields maps should not have the same header and backing")
	}

	allocated := Value{Kind: ValueObject, Ref: 41, Fields: make(map[string]Value)}
	if valueSameHeaderAndBacking(Value{Kind: ValueObject, Ref: 41}, allocated) {
		t.Fatal("nil-to-allocated Fields should not have the same header and backing")
	}

	for name, mutate := range map[string]func(*Value){
		"complete field inventory":   func(value *Value) { value.sobjectFieldMapPolicy |= completeFieldInventory },
		"shared map backing":         func(value *Value) { value.mapBackingShared = true },
		"canonical describe entries": func(value *Value) { value.globalDescribeEntriesCanonical = true },
		"CMS topic fixture object":   func(value *Value) { value.cmsTopicFixtureObject = true },
		"shared entries across VMs":  func(value *Value) { value.mapEntriesShared = true },
		"shared fields across VMs":   func(value *Value) { value.fieldsShared = true },
		"type":                       func(value *Value) { value.Type = "Contact" },
		"text":                       func(value *Value) { value.Text = "changed" },
		"native pagination cursor":   func(value *Value) { value.nativePaginationCursor = true },
		"measured token spelling":    func(value *Value) { value.inventoryDisplayName = 1 },
		"hidden flag":                func(value *Value) { value.schemaIDConstructor = true },
		"blank schema constructor":   func(value *Value) { value.schemaBlankConstructor = true },
		"loaded schema constructor":  func(value *Value) { value.schemaLoadedConstructor = true },
		"clone of identified record": func(value *Value) { value.sobjectClonedFromIdentifiedRecord = true },
		"dependency literal origin":  func(value *Value) { value.dependencyClassLiteral = true },
		"compound Address literal":   func(value *Value) { value.jsonCompoundAddressClassLiteral = true },
		"generator buffer":           func(value *Value) { value.jsonGeneratorBuffer = &jsonGeneratorBuffer{} },
		"SOQL projection":            func(value *Value) { value.soqlProjection = &soqlProjectionMetadata{} },
		"optional check":             func(value *Value) { value.optionalChecked = new(bool) },
		"list map null key flag":     func(value *Value) { value.sobjectListNullMapKey = true },
		"set ownership token":        func(value *Value) { value.setPrimitive(&primitiveSetState{}) },
		"report empty dimension":     func(value *Value) { value.reportEmptyDimension = true },
		"datetime week term":         func(value *Value) { value.datetimeWeekTerm = 18 },
		"describe key-set text":      func(value *Value) { value.describeKeySetText = true },
		"describe key-set read-only": func(value *Value) { value.describeKeySetReadOnly = true },
		"omit SystemModstamp":        func(value *Value) { value.sobjectFieldMapPolicy |= omitMetadataSystemModstamp },
		"empty currency display":     func(value *Value) { value.soqlEmptyCurrencyDisplay = true },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := base
			mutate(&candidate)
			if valueSameHeaderAndBacking(base, candidate) {
				t.Fatal("changed Value field should prevent elision")
			}
		})
	}

	emptyLeft := Object("Account")
	emptyRight := emptyLeft
	emptyRight.Fields = make(map[string]Value)
	if valueSameHeaderAndBacking(emptyLeft, emptyRight) {
		t.Fatal("distinct empty Fields maps should not have the same backing")
	}
}

func TestValueSameHeaderAndBackingGuardsValueFieldCount(t *testing.T) {
	if got, want := reflect.TypeOf(Value{}).NumField(), 49; got != want {
		t.Fatalf("valueSameHeaderAndBacking must be updated for Value fields: got %d, want %d", got, want)
	}
}

func TestSameContentHeadersGuardsCollFieldCount(t *testing.T) {
	if got, want := reflect.TypeOf(Coll{}).NumField(), 16; got != want {
		t.Fatalf("sameContentHeaders must be updated for Coll fields: got %d, want %d", got, want)
	}
}

func TestSameContentHeadersComparesDigestMark(t *testing.T) {
	plain := Map()
	marked := plain
	marked.Coll = marked.fork()
	if !sameContentHeaders(plain.Coll.root(), marked.Coll.root()) {
		t.Fatal("a copy of the header should have the same content")
	}
	marked.Coll.digested = true
	if sameContentHeaders(plain.Coll.root(), marked.Coll.root()) {
		t.Fatal("a map whose lookups try digests is not the same as one without")
	}
}

func TestSameCoercionRepresentationDistinguishesEmptyCurrencyDisplay(t *testing.T) {
	plain := String("")
	display := String("")
	display.soqlEmptyCurrencyDisplay = true
	if sameCoercionRepresentation(plain, display) {
		t.Fatal("an empty currency display reads differently from plain empty text")
	}
	if !sameCoercionRepresentation(display, display) {
		t.Fatal("identical empty currency displays should share a representation")
	}
}

func TestListMapNullKeyFlagChangeDoesNotElideRecordPropagation(t *testing.T) {
	before := Object("Account")
	before.Ref = 41
	before.Fields["Name"] = String("before")
	after := before
	after.sobjectListNullMapKey = true

	if (&VM{}).shouldElideRecordScopeWalk(before, after) {
		t.Fatal("changing the list-based null key flag must retain record propagation")
	}
}
