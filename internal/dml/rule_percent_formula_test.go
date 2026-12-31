package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A rule compares the number that a percent formula field shows: 25 for 0.25. No
// captured row has such a field in a rule. A flow filter reads it so
// (flow-filter-operators/letters-ijk/run2 K_Pct_Eq_recPf).
func TestRuleReadsPercentFormulaAsShown(t *testing.T) {
	org := testOrg()
	state := org.Objects["Account"]
	state.Definition.Fields["Part__c"] = storage.Field{APIName: "Part__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 18, Scale: 4, ScaleSpecified: true}
	for name, kind := range map[string]string{"Margin__c": "PERCENT", "Plain__c": "DOUBLE"} {
		state.Definition.Fields[name] = storage.Field{APIName: name, Type: storage.FieldCalculated, DisplayType: kind, Formula: "Part__c", FormulaTreatBlanksAs: "BlankAsBlank", Precision: 18, Scale: 2, ScaleSpecified: true}
	}
	org.Objects["Account"] = state
	engine := NewEngine(&org)
	for _, tc := range []struct {
		field, operation, value string
		want, wantEmpty         bool
	}{
		{"Margin__c", "lessThan", "20", false, true},
		{"Margin__c", "lessOrEqual", "25", true, true},
		{"Margin__c", "lessOrEqual", "24.9", false, true},
		{"Margin__c", "greaterThan", "20", true, false},
		{"Margin__c", "greaterOrEqual", "25", true, false},
		{"Margin__c", "greaterOrEqual", "25.1", false, false},
		{"Margin__c", "equals", "25", true, false},
		{"Margin__c", "equals", "0.25", false, false},
		{"Margin__c", "notEqual", "25", false, true},
		{"Plain__c", "equals", "0.25", true, false},
		{"Plain__c", "lessThan", "20", true, true},
	} {
		item := storage.WorkflowCriteriaItem{Field: tc.field, Operation: tc.operation, Value: tc.value}
		for _, kind := range []ruleKind{workflowRule, assignmentRule, autoResponseRule} {
			for _, empty := range []bool{false, true} {
				record, want := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Part__c": storage.DecimalValue("0.25")}}, tc.want
				if empty {
					record.Fields["Part__c"], want = storage.NullValue(), tc.wantEmpty
				}
				if got, ok := ruleRoutes[kind](&engine, item, record, state.Definition); !ok || got != want {
					t.Errorf("rule kind %v: %s %s %s, empty %t: %t %t, want %t", kind, tc.field, tc.operation, tc.value, empty, got, ok, want)
				}
			}
		}
	}
}
