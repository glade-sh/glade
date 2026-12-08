package vm

import (
	"github.com/glade-sh/glade/internal/storage"
	"testing"
)

var retainedTwinPredicate func(string) bool

func TestCustomFieldWithoutTwinAvoidsPredicateAllocation(t *testing.T) {
	machine, row := customFieldHotpathFixture()
	got := testing.AllocsPerRun(100, func() { retainedTwinPredicate = machine.sObjectNamespaceTwinPredicate(&row, "Count__c") })
	if retainedTwinPredicate != nil || got != 0 {
		t.Fatalf("no-twin predicate=%v allocations=%v, want nil and zero", retainedTwinPredicate != nil, got)
	}
}

func TestCustomFieldTwinPredicateKeepsDistinctField(t *testing.T) {
	machine, row := customFieldHotpathFixture()
	state := machine.Org.Objects["Probe__c"]
	state.Definition.Fields["pkg__Count__c"] = storage.Field{APIName: "pkg__Count__c", Type: storage.FieldInteger}
	machine.Org.Objects["Probe__c"] = state
	row.Fields["pkg__Count__c"] = Int(9)
	machine.setExplicitSObjectFieldValue(&row, "Count__c", Int(2))
	if got := row.Fields["pkg__Count__c"]; got.Int != 9 {
		t.Fatalf("packaged twin changed: %#v", got)
	}
}

func TestNamespaceTwinDetectionFieldShapes(t *testing.T) {
	definition := storage.ObjectDefinition{Fields: map[string]storage.Field{
		"Count__c": {APIName: "Count__c"}, "pkg__Count__c": {APIName: "pkg__Count__c"},
	}}
	for _, tc := range []struct {
		name   string
		fields map[string]Value
		want   bool
	}{
		{"local", map[string]Value{"Count__c": Int(1)}, false},
		{"qualified", map[string]Value{"pkg__Count__c": Int(2)}, true},
		{"both", map[string]Value{"Count__c": Int(1), "pkg__Count__c": Int(2)}, true},
		{"malformed", map[string]Value{"__Count__c": Int(2)}, false},
		{"other namespace", map[string]Value{"other__Count__c": Int(2)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			twins := sObjectNamespaceTwinFields(tc.fields, definition)
			_, local := twins["count__c"]
			_, packaged := twins["pkg__count__c"]
			if local != tc.want || packaged != tc.want {
				t.Fatalf("twins=%v, want both=%v", twins, tc.want)
			}
		})
	}
}

func TestRecordConversionKeepsTwinAndExplicitNull(t *testing.T) {
	machine, row := customFieldHotpathFixture()
	state := machine.Org.Objects["Probe__c"]
	state.Definition.Fields["pkg__Count__c"] = storage.Field{APIName: "pkg__Count__c", Type: storage.FieldInteger}
	machine.Org.Objects["Probe__c"] = state
	row.Fields["pkg__Count__c"] = Null
	markExplicitSObjectField(&row, "Count__c")
	markExplicitSObjectField(&row, "pkg__Count__c")
	markUserSetSObjectField(&row, "pkg__Count__c")
	for i := 0; i < 100; i++ {
		record, err := machine.recordFromValue(&row)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := record.GetField("Count__c"); !ok || got.Kind != storage.ValueInteger || got.Integer != 1 {
			t.Fatalf("local twin: %#v, present=%v", got, ok)
		}
		if !record.ExplicitNulls["pkg__Count__c"] {
			t.Fatalf("packaged explicit null missing: %#v", record.ExplicitNulls)
		}
	}
}

func TestRecordConversionKeepsPackagedTwinAndLocalNull(t *testing.T) {
	machine, row := customFieldHotpathFixture()
	state := machine.Org.Objects["Probe__c"]
	state.Definition.Fields["pkg__Count__c"] = storage.Field{APIName: "pkg__Count__c", Type: storage.FieldInteger}
	machine.Org.Objects["Probe__c"] = state
	row.Fields["Count__c"] = Null
	row.Fields["pkg__Count__c"] = Int(2)
	markExplicitSObjectField(&row, "Count__c")
	markExplicitSObjectField(&row, "pkg__Count__c")
	markUserSetSObjectField(&row, "Count__c")
	for i := 0; i < 100; i++ {
		record, err := machine.recordFromValue(&row)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := record.GetField("pkg__Count__c"); !ok || got.Kind != storage.ValueInteger || got.Integer != 2 {
			t.Fatalf("packaged twin: %#v, present=%v", got, ok)
		}
		if !record.ExplicitNulls["Count__c"] {
			t.Fatalf("local explicit null missing: %#v", record.ExplicitNulls)
		}
	}
}
