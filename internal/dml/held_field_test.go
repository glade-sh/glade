package dml

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The defaults pass asks through a filter and gets the same stored value.
func TestHeldFieldIsTheStoredField(t *testing.T) {
	names := []string{"Name", "NAME", "Total__c", "total__c", "ns__Total__c", "NS__TOTAL__C", "b__Total__c", "Site__c", "ns__Site__c", "IsPartner"}
	random := rand.New(rand.NewPCG(9, 10))
	found := 0
	for range 4000 {
		definition := storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{}}
		record := storage.Record{Object: []string{"", "Account"}[random.IntN(2)], Fields: map[string]storage.Value{}}
		for range random.IntN(6) {
			name := names[random.IntN(len(names))]
			definition.Fields[name] = storage.Field{APIName: name, Type: storage.FieldString}
		}
		if random.IntN(3) == 0 {
			record.ExplicitNulls = map[string]bool{names[random.IntN(len(names))]: true}
		}
		// One key only: with two that match, the order of the map decides.
		record.Fields[names[random.IntN(len(names))]] = storage.StringValue("x")
		held := storage.NewFieldFilter(record)
		for _, name := range names {
			value, ok := heldField(&held, record, definition, name)
			want, wanted := formulaStoredField(record, definition, name)
			if ok != wanted || !reflect.DeepEqual(value, want) {
				t.Fatalf("%q of %v: %v %v, want %v %v", name, record.Fields, value, ok, want, wanted)
			}
			if ok {
				found++
			}
		}
	}
	if found == 0 {
		t.Fatal("no field was found")
	}
}

// An org that never asked for its features must not get a profile from here.
func TestCurrencyDefaultsLeaveTheFeaturesAlone(t *testing.T) {
	org := storage.NewOrgState()
	engine := NewEngine(&org)
	org.Features = nil
	record := storage.Record{Object: "Order__c", Fields: map[string]storage.Value{}}
	engine.applyCurrencyInsertDefaults(storage.ObjectDefinition{APIName: "Order__c", Fields: map[string]storage.Field{"Name": {APIName: "Name"}}}, &record)
	if org.Features != nil || len(record.Fields) != 0 {
		t.Errorf("features %v, fields %v", org.Features, record.Fields)
	}
}
