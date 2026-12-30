package storage

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestFlowRulePreservesOmissionAndReferences(t *testing.T) {
	assign := func(source, target string) FlowStep {
		return FlowStep{Kind: "assignment", Assignment: FlowAssignment{SourceField: source, Target: target}}
	}
	rule := FlowRule{
		Variables:     []FlowVariable{{Name: "one"}, {Name: "rec"}, {Name: "copy"}, {Name: "list"}, {Name: "title"}, {Name: "late"}, {Name: "Name"}},
		TextTemplates: map[string]string{"t": "one {!title}", "u": "Hello {!one}"},
		Steps: []FlowStep{
			assign("one", "rec.Note__c"), assign("rec", "copy"), assign("copy", "list"), assign("rec", "rec.Self"),
			{Kind: "loop", Loop: FlowLoop{Name: "Each", CollectionReference: "list", Steps: []FlowStep{assign("Each.Note__c", "late")}}},
			assign("one", "$Record.Text__c"), assign("one", "$Record.Name"),
			{Kind: "recordUpdate", RecordUpdate: FlowRecordUpdate{InputReference: "$Record", InputAssignments: []WorkflowFieldUpdate{{Field: "Other__c", SourceField: "$read.First.name"}}}},
		},
	}
	// Copies and loops keep their own references. The persisted rule carries
	// one reason for the interview and no per-field dependencies.
	rule.PassedOver = "First"
	rule.HasUpdateOrDelete = true
	data, err := json.Marshal(rule)
	if err != nil {
		t.Fatal(err)
	}
	var saved FlowRule
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if !saved.HasUpdateOrDelete {
		t.Fatal("lost Get Records guard")
	}
	if saved.PassedOver != "First" {
		t.Fatalf("lost omission: %q", saved.PassedOver)
	}
	for i, step := range saved.Steps {
		if !reflect.DeepEqual(step.Assignment, rule.Steps[i].Assignment) {
			t.Errorf("assignment %d changed", i)
		}
	}
	if got := saved.Steps[4].Loop.Steps[0].Assignment.SourceField; got != "Each.Note__c" {
		t.Errorf("loop reads %q", got)
	}
	for name, want := range map[string][]string{"t": {"title"}, "u": {"one"}} {
		if got := FlowMergeNames(saved.TextTemplates[name]); !slices.Equal(got, want) {
			t.Errorf("%s reads %q", name, got)
		}
	}
}
