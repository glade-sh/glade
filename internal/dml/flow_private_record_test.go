package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE flow_save_boundaries/org.tsv:19,31,43 istest 62.0 67.0 68.0.
// A standalone engine has no Apex host to perform the access check.
func TestFlowPrivateRecordPreserved(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	inserted := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("private")}}})[0]
	if !inserted.Success {
		t.Fatal(inserted.Error)
	}
	variable := storage.FlowVariable{Name: "row", IsInput: true, DataType: "SObject", ObjectType: "Account"}
	child := storage.FlowRule{Name: "Remove", Active: true, ProcessType: "AutoLaunchedFlow", Variables: []storage.FlowVariable{variable}, Steps: []storage.FlowStep{{
		Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Delete", ObjectName: "Account", InputReference: "row"},
	}}}
	org.Metadata.Flows = []storage.FlowRule{child}
	parent := storage.FlowRule{Name: "Parent", Active: true, RunInMode: "UserMode", Variables: []storage.FlowVariable{variable}, Steps: []storage.FlowStep{{
		Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Delegate", FlowName: child.Name, InputAssignments: []storage.WorkflowFieldUpdate{{Field: "row", SourceField: "row"}}},
	}}}
	engine.UserModeRecordVisible = func(_ string, r storage.Record) bool { return r.ID != inserted.ID }
	input := FlowInterviewInput{InterviewStart: true, Records: map[string]storage.Record{"row": {Object: "Account", ID: inserted.ID}}}
	err := engine.RunAutolaunchedFlow(parent, input)
	row, found := org.Objects["Account"].Records[inserted.ID]
	if err == nil || !found || row.System.IsDeleted {
		t.Fatalf("hidden row after delete: found=%t deleted=%t err=%v", found, row.System.IsDeleted, err)
	}
}

// Cached share answers may not survive a trigger or an invalid criterion.
func TestFlowDeleteEndsAccessPass(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	row := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("match")}}
	if saved := engine.Insert([]storage.Record{row})[0]; !saved.Success {
		t.Fatal(saved.Error)
	}
	opened, closed, writes := 0, 0, 0
	engine.SetRecordAccessPass(func() func() { opened++; return func() { closed++ } })
	engine.UserModeRecordVisible = func(_ string, _ storage.Record) bool {
		if opened != closed+1 {
			t.Fatal("candidate outside access pass")
		}
		return true
	}
	engine.FlowDML = func(op string, rows []storage.Record, _ Options) ([]Result, error) {
		if opened != closed || op != "delete" || len(rows) != 1 {
			t.Fatal("invalid delete or open access pass")
		}
		writes++
		return []Result{{Success: true}}, nil
	}
	frame := newFlowFrame()
	frame.userMode = true
	for i, op := range []string{"unsupported", "equals"} {
		del := storage.FlowRecordDelete{Name: "Remove", ObjectName: "Account", Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: op, Value: "match"}}}
		n, err := engine.executeFlowRecordDelete(del, storage.Record{}, storage.ObjectDefinition{}, frame)
		if (err == nil) != (i == 1) || n != i || writes != i || opened != i+1 || closed != opened {
			t.Fatalf("operation=%s n=%d err=%v writes=%d passes=%d/%d", op, n, err, writes, opened, closed)
		}
	}
}
