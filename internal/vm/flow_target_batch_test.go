package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE flow_caller_read/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
// The child saves both rows together before the caller reads them.
// So does one with a fault connector: NATIVE flow_fault_path_writes/org.tsv
// own_good and del_good istest 50.0 62.0 67.0 68.0, there without a subflow.
func TestFlowTargetSaveBoundaries(t *testing.T) {
	match := []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", SourceField: "Name"}}
	assign := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Finish", Target: "finished", LiteralValue: "done"}}
	lookup := storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Read", ObjectName: "FC__c", GetFirstRecordOnly: true, StoreOutputAutomatically: true, Criteria: match}}
	for _, op := range []string{"update", "delete"} {
		for _, tail := range []string{"assign", "read", "fault"} {
			t.Run(op+"/"+tail, func(t *testing.T) {
				save := storage.FlowStep{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Remove", ObjectName: "FC__c", Criteria: match}}
				if op == "update" {
					save = storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Mark", ObjectName: "FC__c", Criteria: match, InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Tag__c", LiteralValue: "done"}}}}
				}
				if tail == "fault" {
					save.FaultBranch = []storage.FlowStep{assign}
				}
				child := storage.FlowRule{Name: "Child", Active: true, ProcessType: "AutoLaunchedFlow", Steps: []storage.FlowStep{save, assign}}
				steps := []storage.FlowStep{{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Call", FlowName: child.Name}}, assign}
				want := 3
				if tail == "read" {
					steps = append(steps, lookup)
				}
				machine := flowCreateInputVM(t, steps)
				machine.Org.Metadata.Flows = []storage.FlowRule{child}
				machine.SetLimitMode(LimitModeStrict)
				runFlowCreateInput(t, machine, `insert new List<FC__c>{new FC__c(Name='red'),new FC__c(Name='blue')};
                    insert new List<Account>{new Account(Name='red'),new Account(Name='blue')};`)
				if got := machine.limits.DMLStatements; got != want {
					t.Fatalf("DML statements = %d, want %d", got, want)
				}
				for _, row := range machine.Org.Objects["FC__c"].Records {
					if op == "update" && row.Fields["Tag__c"].String != "done" || op == "delete" && !row.System.IsDeleted {
						t.Fatal("missing write")
					}
				}
			})
		}
	}
}

// NATIVE flow_save_grouping/org.tsv:2,11,20,29. The failed chunk must
// retain its position even when earlier chunks have been rolled back.
func TestFlowTargetLaterChunk(t *testing.T) {
	for _, op := range []string{"update", "delete"} {
		t.Run(op, func(t *testing.T) {
			match := []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", SourceField: "Name"}}
			step := storage.FlowStep{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Remove", ObjectName: "FC__c", Criteria: match}}
			ref := "Trigger.old"
			if op == "update" {
				ref = "Trigger.new"
				step = storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Change", ObjectName: "FC__c", Criteria: match, InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Tag__c", SourceField: "Name"}}}}
			}
			machine := flowCreateInputVM(t, []storage.FlowStep{step})
			trigger, err := CompileAnonymous("for (FC__c row : " + ref + ") if (row.Name=='last') row.addError('refused');")
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "RejectLast", Object: "FC__c", Timing: triggerTimingBefore, Operation: op, Program: trigger}); err != nil {
				t.Fatal(err)
			}
			runFlowCreateInput(t, machine, `
                List<FC__c> rows = new List<FC__c>();
                for (Integer i=0;i<400;i++) rows.add(new FC__c(Name='first'));
                rows.add(new FC__c(Name='last'));
                insert rows;
                List<Database.SaveResult> saved = Database.insert(new List<Account>{
                    new Account(Name='first'), new Account(Name='last')
                },false);
                System.assert(saved[0].isSuccess());
                System.assertEquals(false,saved[1].isSuccess());
                System.assertEquals('FIELD_CUSTOM_VALIDATION_EXCEPTION',String.valueOf(saved[1].getErrors()[0].getStatusCode()));
                System.assertEquals(1,[SELECT count() FROM Account WHERE Name='first']);
                System.assertEquals(0,[SELECT count() FROM Account WHERE Name='last']);
            `)
			changed := 0
			for _, row := range machine.Org.Objects["FC__c"].Records {
				if row.System.IsDeleted || row.Fields["Tag__c"].String == "first" {
					changed++
				}
			}
			if changed != 400 {
				t.Fatalf("%d changes, want 400", changed)
			}
		})
	}
}
