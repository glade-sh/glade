package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The last update of a shared action joins the targets of its interviews.
// Identical edits of the same target need only one row.
func TestFlowActionBatchSharesTerminalUpdates(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	row := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("before")}}
	saved := engine.Insert([]storage.Record{row.Clone(), row.Clone()})
	object := org.Objects["Account"]
	var sources []storage.Record
	for _, r := range saved {
		if !r.Success {
			t.Fatal(r.Error)
		}
		engine.markCreatedAutomation(r.ID)
		sources = append(sources, object.Records[r.ID])
	}
	update := storage.FlowRecordUpdate{Name: "Write", ObjectName: "Account",
		Criteria:         []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "before"}},
		InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "after"}},
	}
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "Batch", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{
			{Kind: "action", Action: storage.FlowAction{Name: "Run", ActionType: "apex"}},
			{Kind: "recordUpdate", RecordUpdate: update},
		},
	}}
	org.Objects["Account"] = object
	engine.FlowActionBatchInvoker = func(storage.FlowAction, []FlowActionRequest) error { return nil }
	calls := 0
	engine.FlowDML = func(op string, rows []storage.Record, _ Options) ([]Result, error) {
		calls++
		if op != "update" || len(rows) != 2 || rows[0].ID == rows[1].ID {
			t.Fatalf("save %s with %d rows", op, len(rows))
		}
		return []Result{{Success: true}, {Success: true}}, nil
	}
	if handled, err := engine.ApplyFlowActionBatch(sources, nil); !handled || err != nil || calls != 1 {
		t.Fatalf("handled=%t err=%v saves=%d", handled, err, calls)
	}
}

// As in an Apex trigger's failure list, untouched positions are empty.
func TestFlowSparseSaveFailures(t *testing.T) {
	for _, op := range []string{"insert", "update", "delete"} {
		t.Run(op, func(t *testing.T) {
			org := testOrg()
			engine := NewEngine(&org)
			engine.FlowDML = func(string, []storage.Record, Options) ([]Result, error) {
				return []Result{{}, {StatusCode: "FIELD_CUSTOM_VALIDATION_EXCEPTION", Error: "refused", TriggerAddError: true}}, nil
			}
			_, failed, err := engine.saveFlowRows(op, make([]storage.Record, 2), false)
			if err == nil || failed != 1 {
				t.Fatalf("refused position %d, err %v", failed, err)
			}
		})
	}
}
