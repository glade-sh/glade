package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A record-variable or record-collection Create Records stages only when
// nothing reads the created Id: field writes into the variable do not read
// it; a later read of the variable or of the element's output does.
func TestFlowInputCreateBatchable(t *testing.T) {
	create := func(input string) storage.FlowStep {
		return storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: input}}
	}
	assign := func(name, target, source string) storage.FlowStep {
		return storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: name, Target: target, Operator: "Assign", SourceField: source, LiteralValue: "x"}}
	}
	variables := []storage.FlowVariable{
		{Name: "a", DataType: "SObject", ObjectType: "FC__c"},
		{Name: "col", DataType: "SObject", ObjectType: "FC__c", IsCollection: true},
		{Name: "s", DataType: "String"},
	}
	for name, tc := range map[string]struct {
		steps []storage.FlowStep
		want  bool
	}{
		"variable field writes":  {[]storage.FlowStep{assign("W", "a.Name", ""), create("a")}, true},
		"variable read after":    {[]storage.FlowStep{assign("W", "a.Name", ""), create("a"), assign("R", "s", "a.Id")}, false},
		"output read after":      {[]storage.FlowStep{create("a"), assign("R", "s", "Mk")}, false},
		"variable created twice": {[]storage.FlowStep{create("a"), {Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk2", ObjectName: "FC__c", InputReference: "a"}}}, false},
		"collection":             {[]storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Add", Target: "col", Operator: "Add", SourceField: "a"}}, create("col")}, true},
		"undeclared input":       {[]storage.FlowStep{create("z")}, false},
		"fault connector":        {[]storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: "a"}, FaultTarget: "F"}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			got := flowRuleBatchableCreates(storage.FlowRule{Name: "R", Steps: tc.steps, Variables: variables})[flowFrameKey("Mk")]
			if got != tc.want {
				t.Fatalf("batchable = %v, want %v", got, tc.want)
			}
		})
	}
}
