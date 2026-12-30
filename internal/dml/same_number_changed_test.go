package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// 1 and 1.0 are one number: a flow writes a literal as 1.0, and Apex stores 1.
func TestSameNumberInAnotherFormIsNoChange(t *testing.T) {
	number := func(text string) map[string]storage.Value {
		return map[string]storage.Value{"Name": storage.StringValue("Sprout"), "Level__c": storage.DecimalValue(text)}
	}
	const id = storage.ID("001000000000001")
	for _, tc := range []struct {
		before, after map[string]storage.Value
		changed       bool
	}{
		{number("1"), number("1.0"), false},
		{number("1.0"), number("1"), false},
		{number("0"), number("0.0"), false},
		{number("-2.50"), number("-2.5"), false},
		{number("1"), map[string]storage.Value{"Level__c": storage.IntegerValue(1)}, false},
		{number("1"), number("1.01"), true},
		{number("1"), number("10"), true},
		{number("0"), map[string]storage.Value{"Level__c": storage.NullValue()}, true},
	} {
		org := testOrg()
		state := org.Objects["Account"]
		state.Definition.Fields["Level__c"] = storage.Field{APIName: "Level__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 18, Scale: 2, ScaleSpecified: true}
		org.Objects["Account"] = state
		engine := NewEngine(&org)
		before, after := storage.Record{Object: "Account", ID: id, Fields: tc.before}, storage.Record{Object: "Account", ID: id, Fields: tc.after}
		item := storage.WorkflowCriteriaItem{Field: "Level__c", Operation: "isChanged", Value: "true"}
		if got, ok := evaluateWorkflowCriteriaWithPrior(item, after, state.Definition, "", &before); !ok || got != tc.changed {
			t.Errorf("start %v to %v: changed %t %t", tc.before, tc.after, got, ok)
		}
		frame := newFlowFrame()
		frame.saveDecisions, frame.priorDecisions, frame.recordCreations = true, true, engine.RecordCreations
		frame.records[flowFrameKey("$Record__Prior")] = before
		if got, ok := evaluateFlowDecisionChange(item, after, state.Definition, "", frame); !ok || got != tc.changed {
			t.Errorf("decision %v to %v: changed %t %t", tc.before, tc.after, got, ok)
		}
		same := storage.WorkflowCriteriaItem{Field: "Level__c", Operation: "equals", Value: "{!$Record__Prior.Level__c}"}
		if got, handled, ok := engine.flowRecordPriorReferenceCriterion(same, after, state.Definition, frame); !handled || !ok || got == tc.changed {
			t.Errorf("$Record__Prior %v to %v: equal %t %t %t", tc.before, tc.after, got, handled, ok)
		}
		delete(before.Fields, "Name")
		delete(after.Fields, "Name")
		if got := !sameFlowEdits(before, after); got != tc.changed {
			t.Errorf("two edits %v and %v: differ %t", tc.before, tc.after, got)
		}
	}
}
