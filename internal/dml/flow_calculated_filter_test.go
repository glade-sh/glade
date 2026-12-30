package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A filter of Get, Update and Delete Records on a field that Salesforce calculates: the
// field has its result and is not empty. One that Glade cannot calculate fails the element,
// also for a fixed value, and the error names it. A roll-up without a child is 0.
//
// NATIVE captures flow-filter-operators/more-types Fx_* and Fn_*, and empty-matrix G,
// istest 62.0.
func TestFlowFilterOnACalculatedField(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Text__c": {APIName: "Text__c", Type: storage.FieldString}, "Num__c": {APIName: "Num__c", Type: storage.FieldDecimal}, "Day__c": {APIName: "Day__c", Type: storage.FieldDate},
		"TextF__c": {APIName: "TextF__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "Text__c"},
		"NumF__c":  {APIName: "NumF__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "Num__c * 2", FormulaTreatBlanksAs: "BlankAsBlank"},
		"DayF__c":  {APIName: "DayF__c", Type: storage.FieldCalculated, DisplayType: "DATE", Formula: "Day__c"},
		"Bad__c":   {APIName: "Bad__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "NOSUCHFUNCTION(Text__c)"},
		"Share__c": {APIName: "Share__c", Type: storage.FieldCalculated, DisplayType: "PERCENT", Formula: "Num__c"},
		"Box__c":   {APIName: "Box__c", Type: storage.FieldBoolean}, "BoxF__c": {APIName: "BoxF__c", Type: storage.FieldCalculated, DisplayType: "BOOLEAN", Formula: `Text__c = "x"`},
		"Count__c": {APIName: "Count__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "Kid__c.Node__c", SummarizedField: "Kid__c.Node__c"},
	}}
	storage.EnsureStandardObject(&org, "User")
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	org.Objects["Kid__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Kid__c", Fields: map[string]storage.Field{"Node__c": {APIName: "Node__c", Type: storage.FieldReference, ReferenceTo: []string{"Node__c"}}}}}
	engine := NewEngine(&org)
	records := map[string]storage.Record{
		"same":  {ID: "a01000000000001", Object: "Node__c", Fields: map[string]storage.Value{"Text__c": storage.StringValue("x"), "Num__c": storage.DecimalValue("5"), "Day__c": storage.DateValue("2026-06-15"), "Box__c": storage.BooleanValue(true), "Count__c": storage.IntegerValue(2)}},
		"other": {ID: "a01000000000002", Object: "Node__c", Fields: map[string]storage.Value{"Text__c": storage.StringValue("y"), "Num__c": storage.DecimalValue("7"), "Day__c": storage.DateValue("2026-06-20"), "Box__c": storage.BooleanValue(false), "Count__c": storage.IntegerValue(3)}},
		"bare":  {ID: "a01000000000003", Object: "Node__c", Fields: map[string]storage.Value{}},
	}
	null := storage.NullValue()
	for _, c := range []struct {
		field, operation string
		value            storage.Value
		fixed            string // Set for a value that the flow has itself.
		found            string // "-" for a filter that fails.
	}{
		{"TextF__c", "equals", null, "", "bare"}, {"TextF__c", "notequal", null, "", "same other"},
		{"TextF__c", "contains", null, "", "same other"}, {"TextF__c", "StartsWith", null, "", "same other"},
		{"TextF__c", "equals", storage.StringValue("x"), "", "same"}, {"TextF__c", "notequal", storage.StringValue("x"), "", "other bare"},
		{"TextF__c", "contains", storage.StringValue("x"), "", "same"}, {"TextF__c", "StartsWith", storage.StringValue("x"), "", "same"},
		{"TextF__c", "isNull", storage.BooleanValue(true), "", "bare"}, {"TextF__c", "isNull", null, "", "same other"},
		{"TextF__c", "equals", null, "X", "same"}, {"TextF__c", "notequal", null, "x", "other bare"}, {"TextF__c", "contains", null, "y", "other"},
		{"NumF__c", "equals", null, "", "bare"}, {"NumF__c", "notequal", null, "", "same other"}, {"NumF__c", "GreaterThan", null, "", "same other"},
		{"NumF__c", "equals", storage.DecimalValue("10"), "", "same"}, {"NumF__c", "notequal", storage.DecimalValue("10"), "", "other bare"},
		{"NumF__c", "GreaterThan", storage.DecimalValue("10"), "", "other"}, {"NumF__c", "LessThanOrEqualTo", storage.DecimalValue("10"), "", "same"},
		{"NumF__c", "equals", null, "10", "same"}, {"NumF__c", "notequal", null, "10", "other bare"}, {"NumF__c", "GreaterThan", null, "10", "other"},
		{"DayF__c", "equals", null, "", "bare"}, {"DayF__c", "equals", storage.DateValue("2026-06-15"), "", "same"}, {"DayF__c", "GreaterThan", storage.DateValue("2026-06-15"), "", "other"},
		{"Count__c", "equals", null, "", ""}, {"Count__c", "notequal", null, "", "same other bare"},
		{"Count__c", "equals", storage.IntegerValue(0), "", "bare"}, {"Count__c", "GreaterThan", storage.IntegerValue(2), "", "other"}, {"Count__c", "equals", null, "0", "bare"},
		{"Share__c", "notequal", storage.DecimalValue("500"), "", "other bare"}, {"Share__c", "GreaterThan", null, "500", "other"},
		{"Box__c", "isNull", null, "false", "same"}, {"Box__c", "isNull", null, "true", ""},
		{"BoxF__c", "isNull", null, "false", "same"}, {"BoxF__c", "isNull", null, "true", ""}, {"BoxF__c", "equals", null, "true", "same"}, {"BoxF__c", "notequal", null, "true", "other bare"},
		{"Bad__c", "equals", null, "", "-"}, {"Bad__c", "notequal", storage.StringValue("x"), "", "-"}, {"Bad__c", "contains", null, "", "-"}, {"Bad__c", "isNull", storage.BooleanValue(true), "", "-"},
		{"Bad__c", "equals", null, "x", "-"}, {"Bad__c", "notequal", null, "x", "-"},
	} {
		item := storage.WorkflowCriteriaItem{Field: c.field, Operation: c.operation, Value: c.fixed}
		if c.fixed == "" {
			item.SourceField = "value"
			item.Bind(&c.value)
		}
		for name, record := range records {
			for element, compare := range map[string]func() (bool, bool){
				"Delete": func() (bool, bool) {
					return engine.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition, storage.ObjectDefinition{}, storage.Record{}, nil)
				},
				"Update": func() (bool, bool) {
					return engine.evaluateFlowRecordUpdateCriterion(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
				},
				"Get": func() (bool, bool) {
					return engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
				},
			} {
				got, known := compare()
				if want := strings.Contains(" "+c.found+" ", " "+name+" "); known != (c.found != "-") || got != want {
					t.Errorf("%s, %s %s %v %q, %s: found %t (known %t), want %s", element, c.field, c.operation, c.value, c.fixed, name, got, known, c.found)
				}
			}

		}
	}
	if len(records["same"].Fields) != 5 {
		t.Errorf("a filter changed the stored record: %v", records["same"].Fields)
	}
}
