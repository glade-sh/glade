package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE flow_parent_counter/org.tsv:2-13 istest 50.0 62.0 67.0 68.0.
// Read and edit one common target. Its trigger observes the actual saves.
func TestFlowElementBatches(t *testing.T) {
	for _, route := range []string{"insert", "partial", "update", "delete", "subflow", "loop", "async", "scheduled", "nested", "beforePartial"} {
		t.Run(route, func(t *testing.T) {
			org := testDataOrg()
			setup := dml.NewEngine(&org)
			seed := []storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("parent")}}}
			if route == "loop" {
				seed = append(seed, seed[0].Clone())
			}
			for _, r := range setup.Insert(seed) {
				if !r.Success {
					t.Fatal(r.Error)
				}
			}
			match := []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "parent"}}
			read := storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Read", ObjectName: "Account", GetFirstRecordOnly: route != "loop", StoreOutputAutomatically: true, Criteria: match}}
			edit := storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Write", ObjectName: "Account", Criteria: match, InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "changed"}}}}
			rule := storage.FlowRule{Name: "EditParent", Active: true, ProcessType: "AutoLaunchedFlow", TriggerType: "RecordAfterSave", RecordTriggerType: "Create", Steps: []storage.FlowStep{read, edit}}
			object := storage.ObjectDefinition{APIName: "Item__c", KeyPrefix: "a06", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}, "Due__c": {APIName: "Due__c", Type: storage.FieldDateTime}}}
			n := 201
			batches, queries, outer := 2, 4, 1
			op := "insert"
			switch route {
			case "partial":
			case "nested":
				outer = 2
			case "update":
				op = "update"
				rule.RecordTriggerType = "Update"
			case "delete":
				// NATIVE flow_batch_visits/org.tsv:2-5: one delete batch for 201.
				batches, queries = 1, 2
				op = "delete"
				rule.TriggerType = "RecordBeforeDelete"
				rule.RecordTriggerType = "Delete"
			case "subflow":
				child := rule
				child.TriggerType = ""
				child.RecordTriggerType = ""
				org.Metadata.Flows = []storage.FlowRule{child}
				rule.Name = "Invoke"
				rule.Steps = []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Call", FlowName: child.Name}}}
			case "loop":
				n = 3
				queries = 3
				rule.Steps = []storage.FlowStep{read, {Kind: "loop", Loop: storage.FlowLoop{Name: "Each", CollectionReference: "Read", IterationOrder: "Asc", Steps: []storage.FlowStep{edit}}}}
			case "async", "scheduled":
				rule.Paths = []storage.FlowPath{{Name: "Later", Kind: route, TimeSource: "RecordField", OffsetUnit: "Minutes", RecordField: "Due__c", Steps: rule.Steps}}
				rule.Steps = nil
			case "beforePartial":
				rule.TriggerType = "RecordBeforeSave"
				rule.Steps = []storage.FlowStep{read}
				batches = 0
				queries = 2
			}
			org.Objects[object.APIName] = storage.ObjectState{Definition: object, Records: map[storage.ID]storage.Record{}}
			rows := make([]storage.Record, n)
			for i := range rows {
				rows[i] = storage.Record{Object: object.APIName, Fields: map[string]storage.Value{"Name": storage.StringValue(fmt.Sprint(i)), "Due__c": storage.DateTimeValue("2020-01-01T00:00:00Z")}}
			}
			if op != "insert" {
				for i, r := range setup.Insert(rows) {
					if !r.Success {
						t.Fatal(r.Error)
					}
					rows[i].ID = r.ID
				}
			}
			state := org.Objects[object.APIName]
			state.Definition.FlowRules = []storage.FlowRule{rule}
			org.Objects[object.APIName] = state
			m := New(nil)
			m.SetOrg(&org)
			if err := m.RegisterClass(Class{Name: "Writes", StaticFields: map[string]Field{"calls": {Name: "calls", Type: "Integer", Access: "public", Static: true, Value: Int(0)}}}); err != nil {
				t.Fatal(err)
			}
			log, err := CompileAnonymous("Writes.calls++;")
			if err != nil {
				t.Fatal(err)
			}
			if err := m.RegisterTrigger(Trigger{Name: "CountWrites", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: log}); err != nil {
				t.Fatal(err)
			}
			result := &Result{}
			var saved []dml.Result
			if route == "nested" {
				saved, err = m.saveFlowRows(op, rows, dml.Options{}, result)
			} else {
				list := typedList("List<Item__c>")
				items := make([]Value, n)
				for i, row := range rows {
					items[i] = flowRecordDMLValue(row)
				}
				list.SetList(items)
				saved, err = m.applyDML(op, list, route != "partial" && route != "beforePartial", "", dml.Options{}, result)
			}
			if err != nil || len(saved) != n || hasDMLFailures(saved) {
				t.Fatalf("saved %d of %d: %v", len(saved), n, err)
			}
			if len(rule.Paths) > 0 {
				if got := len(m.localAsyncJobs); got != batches {
					t.Errorf("queued %d paths, want %d", got, batches)
				}
				if err := m.DrainCommittedAsync(result, func() error { return nil }); err != nil {
					t.Fatal(err)
				}
				for _, parent := range m.Org.Objects["Account"].Records {
					if parent.Fields["Description"].String != "changed" {
						t.Error("deferred path left its parent untouched")
					}
				}
			} else if m.limits.Queries != queries || m.limits.DMLStatements != outer+batches {
				t.Errorf("queries/DML = %d/%d, want %d/%d", m.limits.Queries, m.limits.DMLStatements, queries, outer+batches)
			}
			if len(rule.Paths) == 0 {
				runFlowCreateInput(t, m, fmt.Sprintf("System.assertEquals(%d,Writes.calls);", batches))
			}
		})
	}
}

// Saves without a deferred flow path have no queue or grouping state.
func TestFlowQueueStartsOnDemand(t *testing.T) {
	org := testDataOrg()
	m := New(nil)
	m.SetOrg(&org)
	engine := m.newDMLEngine(&Result{})
	saved := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("No paths")}}})
	if len(saved) != 1 || !saved[0].Success {
		t.Fatalf("insert: %v", saved)
	}
	if engine.FlowPathEnqueuer != nil || len(m.localAsyncJobs) != 0 {
		t.Error("initialized a flow queue for an object without flows")
	}
}
