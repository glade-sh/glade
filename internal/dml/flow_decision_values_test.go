package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The kinds that the captured rows do not hold follow the same rules: a time by its
// instant, an Id in 15 and 18 characters.
func TestFlowDecisionHolds(t *testing.T) {
	at := storage.DateTimeValue
	for _, tc := range []struct {
		left, right storage.Value
		operation   string
		want        bool
	}{
		{at("2026-01-05T10:00:00Z"), at("2026-01-05T10:00:00.000Z"), "equals", true},
		{at("2026-01-05T02:00:00-08:00"), at("2026-01-05T10:00:00.000Z"), "equals", true},
		{at("2026-01-05T10:00:01Z"), at("2026-01-05T10:00:00.000Z"), "greaterThan", true},
		{at("2026-01-05T09:00:00Z"), at("2026-01-05T10:00:00.000Z"), "lessThanOrEqualTo", true},
		{storage.NullValue(), at("2026-01-05T10:00:00.000Z"), "lessThan", true},
		{storage.IDValue("001000000000001AAA"), storage.StringValue("001000000000001"), "equals", true},
		{storage.DecimalValue("7.50"), storage.DecimalValue("7.5"), "equals", true},
		{storage.StringValue(" Guide "), storage.StringValue("guide"), "equals", true},
		{storage.StringValue(" Guide "), storage.StringValue("guide"), "notEqual", false},
		{storage.BooleanValue(false), storage.NullValue(), "equals", false},
		{storage.BooleanValue(false), storage.NullValue(), "notEqual", true},
	} {
		operation := map[string]string{"greaterThan": "greaterthan", "lessThan": "lessthan", "lessThanOrEqualTo": "lessthanorequalto", "notEqual": "notequal"}[tc.operation]
		if operation == "" {
			operation = tc.operation
		}
		if got := flowDecisionHolds(operation, tc.left, tc.right); got != tc.want {
			t.Errorf("%v %s %v: %v", tc.left, tc.operation, tc.right, got)
		}
	}
}

// A name alone in a formula of a decision is the variable, also when it is empty and the
// record has a field of that name (flow_formula_frame/org.tsv DECIDE).
func TestFlowInterviewFormulaRecordKeepsNamesApart(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	engine := NewEngine(&org)
	record := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Site": storage.StringValue("RECORD")}}
	frame := &flowFrame{
		variables: map[string]storage.FlowVariable{"site": {Name: "Site", DataType: "String"}},
		scalars:   map[string]storage.Value{},
		records:   map[string]storage.Record{"$record": record},
	}
	if got := engine.flowInterviewFormulaRecord(frame, &record, org.Objects["Account"].Definition, `ISBLANK(Site)`).Fields["site"]; got.Kind != storage.ValueNull {
		t.Errorf("empty variable: %#v", got)
	}
	frame.scalars["site"] = storage.StringValue("VARIABLE")
	if got := engine.flowInterviewFormulaRecord(frame, &record, org.Objects["Account"].Definition, `Site & $Record.Site`).Fields; got["site"].String != "VARIABLE" || got["$record.Site"].String != "RECORD" {
		t.Errorf("both names: %#v", got)
	}
	if got := engine.flowInterviewFormulaRecord(frame, &record, org.Objects["Account"].Definition, `Name`).Fields; got["Site"].String != "RECORD" {
		t.Errorf("a formula without the variable: %#v", got)
	}
}
