package storage

import "testing"

func TestSpreadUnfilledKeepsFieldsApart(t *testing.T) {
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
	by := map[string]string{"one": "First", "first": "First"}
	rule.SpreadUnfilled(by)
	for name, want := range map[string]string{
		"one": "First", "One": "First", "rec.Note__c": "First", "rec.Name": "", "rec": "", "copy.note__c": "First", "copy.Name": "",
		"list": "", "Each.Note__c": "First", "Each.Name": "", "late": "First", "title": "", "t": "", "u": "First",
		"$Record.Text__c": "First", "Text__c": "First", "$Record.Name": "First", "Name": "", "$Record.Other__c": "First",
		"$Record.Mode__c": "", "$Record": "", "First.name": "First", "$User.one": "", "": "",
	} {
		if got := FlowUnfilledBy(by, name, rule.declares); got != want {
			t.Errorf("%q is unfilled by %q, want %q", name, got, want)
		}
	}
}
