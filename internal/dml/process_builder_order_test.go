package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// process_builder_review_reverse/org.tsv records registration order for tied priorities.
func TestProcessBuilderTriggerOrder(t *testing.T) {
	for _, tc := range []struct {
		name  string
		order [3]int
		want  []string
	}{
		{"registered", [3]int{1, 2, 3}, []string{"Z", "A", "Late"}},
		{"legacy", [3]int{}, []string{"A", "Z", "Late"}},
		{"partial", [3]int{1, 0, 3}, []string{"A", "Z", "Late"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			account := org.Objects["Account"]
			account.Definition.FlowRules = []storage.FlowRule{
				{Name: "Late", TriggerOrder: 20, ProcessRegistrationOrder: tc.order[0], Active: true, ProcessType: "Workflow", TriggerType: "RecordAfterSave"},
				{Name: "Z", TriggerOrder: 10, ProcessRegistrationOrder: tc.order[1], Active: true, ProcessType: "Workflow", TriggerType: "RecordAfterSave"},
				{Name: "A", TriggerOrder: 10, ProcessRegistrationOrder: tc.order[2], Active: true, ProcessType: "Workflow", TriggerType: "RecordAfterSave"},
			}
			org.Objects["Account"] = account
			engine := NewEngine(&org)
			var seen []string
			engine.AutomationTracer = func(event string, args map[string]any) {
				if event == "apex.flow.rule" {
					seen = append(seen, args["flow"].(string))
				}
			}
			results := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Priority")}}})
			if len(results) != 1 || !results[0].Success {
				t.Fatalf("insert = %#v", results)
			}
			if !slices.Equal(seen, tc.want) {
				t.Fatalf("processes ran in order %v, want %v", seen, tc.want)
			}
		})
	}
}

// The reverse-order capture shows that related updates can revisit a row
// without dispatching the active Process Builder cohort a second time.
func TestRunningProcessDoesNotSuppressWorkflowOnRecordSave(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Pipeline")}}})
	if len(results) != 1 || !results[0].Success {
		t.Fatalf("insert = %#v", results)
	}
	id := results[0].ID
	account := org.Objects["Account"]
	account.Definition.Fields["Description"] = storage.Field{APIName: "Description", Type: storage.FieldString}
	account.Definition.WorkflowRules = []storage.WorkflowRule{{
		Name: "SetDescription", Active: true, Formula: "true",
		FieldUpdates: []storage.WorkflowFieldUpdate{{Name: "SetDescription", Field: "Description", LiteralValue: "updated"}},
	}}
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "CurrentProcess", Active: true, ProcessType: "Workflow", TriggerType: "RecordAfterSave",
	}}
	org.Objects["Account"] = account
	engine.runningProcessRecords = []storage.ID{id}
	var processes int
	engine.AutomationTracer = func(event string, _ map[string]any) {
		if event == "apex.flow.rule" {
			processes++
		}
	}
	result, err := engine.ApplyAutomation("Account", id)
	if err != nil {
		t.Fatal(err)
	}
	description, _ := org.Objects["Account"].Records[id].GetField("Description")
	if !result.WorkflowUpdated || description.String != "updated" || processes != 0 {
		t.Fatalf("save ran %d processes, workflow updated=%t, description=%q", processes, result.WorkflowUpdated, description.String)
	}
}
