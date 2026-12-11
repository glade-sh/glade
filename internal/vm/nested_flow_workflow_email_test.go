package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestNestedFlowWorkflowEmailRollback(t *testing.T) {
	for _, tc := range []struct {
		name, target, source string
		emails               int
		testQueue, chunked   bool
		loadData             bool
	}{
		{"accepted", "Updated", "Start", 1, false, false, false},
		{"before_update", "Updated", "Start", 1, false, false, false},
		{"test_accepted", "Updated", "Start", 1, true, false, false},
		{"caught_fault", "Target", "Caught", 0, false, false, false},
		{"test_caught_fault", "Target", "Caught", 0, true, false, false},
		{"outer_fault", "Target", "", 0, false, false, false},
		{"test_outer_fault", "Target", "", 0, true, false, false},
		{"chunk_fault", "Target", "", 0, false, true, false},
		{"test_chunk_fault", "Target", "", 0, true, true, false},
		{"load_data_fault", "Target", "", 0, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const signature = "AsyncOptions opts = new AsyncOptions(); opts.setDuplicateSignature(QueueableDuplicateSignature.builder().addString('update').build()); "
			machine, method := flowSObjectInputMachine(t, "SubmitJob", "List<Account>", signature+"System.enqueueJob(new UpdateWorker(), opts);")
			registerQueueableWorkerForMethodTest(t, machine, "UpdateWorker", "insert new Account(Name='FromRejectedUpdate');")
			registerQueueableWorkerForMethodTest(t, machine, "EarlierWorker", "insert new Account(Name='Earlier');")
			org := machine.Org
			storage.EnsureDeterministicPlatformData(org)
			object := org.Objects["Account"]
			named := func(name string) []storage.WorkflowCriteriaItem {
				return []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: name}}
			}
			object.Definition.WorkflowRules = []storage.WorkflowRule{{
				Name: "Notify", Active: true, Criteria: named("Updated"), EmailAlerts: []storage.WorkflowEmailAlert{{Name: "Updated"}},
			}}
			object.Definition.FlowRules = []storage.FlowRule{{
				Name: "ChangeTarget", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create", Criteria: named("Start"),
				Steps: []storage.FlowStep{{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{
					Name: "UpdateTarget", ObjectName: "Account", Criteria: named("Target"),
					InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "Updated"}},
				}, FaultBranch: []storage.FlowStep{{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "Caught"}}}}}},
			}, {
				Name: "Submit", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update", Criteria: named("Updated"),
				Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{
					Name: "Submit", ActionType: "apex", ClassName: method.ClassName, MethodName: "copyRecords",
					Inputs: []storage.WorkflowFieldUpdate{{Name: "records", SourceField: "$Record"}},
				}}},
			}, {
				Name: "RejectUpdate", TriggerOrder: 1, Active: tc.source == "Caught", TriggerType: "RecordAfterSave", RecordTriggerType: "Update", Criteria: named("Updated"),
				Steps: []storage.FlowStep{{Kind: "customError", CustomError: storage.FlowCustomError{Messages: []storage.FlowCustomErrorMessage{{Message: "Rejected"}}}}},
			}}
			if tc.name == "before_update" {
				trigger, err := CompileAnonymous("for (Account row : Trigger.new) { if (row.Phone == 'Filled') row.Phone = 'Verified'; }")
				if err != nil {
					t.Fatal(err)
				}
				if err := machine.RegisterTrigger(Trigger{Name: "VerifyPhone", Object: "Account", Timing: "before", Operation: "update", Program: trigger}); err != nil {
					t.Fatal(err)
				}
				object.Definition.FlowRules[1].Criteria = append(named("Updated"), storage.WorkflowCriteriaItem{Field: "Phone", Operation: "equals", Value: "Verified"})
				object.Definition.FlowRules = append(object.Definition.FlowRules, storage.FlowRule{
					Name: "FillPhone", Active: true, TriggerType: "RecordBeforeSave", RecordTriggerType: "Update", Criteria: named("Updated"),
					Steps: []storage.FlowStep{{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Phone", LiteralValue: "Filled"}}}},
				})
			}
			if tc.source == "" {
				reject := object.Definition.FlowRules[2]
				if tc.chunked {
					reject.Active = true
					reject.RecordTriggerType = "Create"
					reject.Criteria = named("Reject")
					object.Definition.FlowRules = append(object.Definition.FlowRules, reject)
				} else {
					object.Definition.FlowRules[0].Steps = append(object.Definition.FlowRules[0].Steps, reject.Steps[0])
				}
			}
			org.Objects["Account"] = object
			if tc.testQueue {
				machine.EnableTestContext()
			}
			operation := "insert new Account(Name='Start');"
			if tc.chunked {
				if err := machine.RegisterTrigger(Trigger{Name: "ChunkAccounts", Object: "Account", Timing: "before", Operation: "insert"}); err != nil {
					t.Fatal(err)
				}
				operation = "List<Account> rows = new List<Account>{new Account(Name='Start')}; " +
					"for (Integer i=1; i<200; i++) rows.add(new Account(Name='Padding')); " +
					"rows.add(new Account(Name='Reject')); insert rows;"
			}
			if tc.loadData {
				org.Metadata.StaticResources = []storage.StaticResourceMetadata{{
					Name: "Accounts", Content: "Name\nStart\n" + strings.Repeat("Padding\n", 199) + "Reject\n",
				}}
				operation = "Test.loadData(Account.SObjectType, 'Accounts');"
			}
			if tc.source == "" && !tc.loadData {
				operation = "try { " + operation + " System.assert(false); } catch (DmlException ex) { System.assert(ex.getMessage().contains('Rejected')); }"
			}
			prelude := "System.enqueueJob(new EarlierWorker()); insert new Account(Name='Target'); "
			if tc.source != "Start" && !tc.loadData {
				operation += signature + "try { System.enqueueJob(new EarlierWorker(), opts); } " +
					"catch (DuplicateMessageException ex) { System.debug('rejected signature retry'); }"
			}
			program, err := CompileAnonymous(prelude + operation)
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if tc.loadData {
				if err == nil || !strings.Contains(err.Error(), "Rejected") {
					t.Fatalf("Test.loadData error = %v, want the last chunk rejected", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 0 {
				t.Errorf("retry after rollback: %v", result.Debug)
			}
			if err := machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			names := map[string]bool{}
			for _, record := range org.Objects["Account"].Records {
				names[record.Fields["Name"].String] = true
			}
			if !names["Earlier"] || names["FromRejectedUpdate"] != (tc.source == "Start") {
				t.Errorf("rows after queue drain = %v", names)
			}
			if names["Padding"] || names["Reject"] || !names[tc.target] || names["Start"] != (tc.source == "Start") || names["Caught"] != (tc.source == "Caught") || len(result.CapturedEmails) != tc.emails {
				t.Fatalf("stored names %v, captured emails %d; want %s, %s and %d emails", names, len(result.CapturedEmails), tc.target, tc.source, tc.emails)
			}
			if tc.name == "before_update" {
				// Running the before trigger on each target lets the after-save
				// action enqueue the same signature twice and fault after the first write.
				runFlowChangedTransactionSource(t, machine, `
insert new List<Account>{new Account(Name='Target'), new Account(Name='Target')};
insert new Account(Name='Start');
System.assertEquals(2, [SELECT count() FROM Account WHERE Name='Updated' AND Phone=null]);
System.assertEquals(0, [SELECT count() FROM Account WHERE Name='Caught']);`)
				object := org.Objects["Account"]
				phone := object.Definition.Fields["Phone"]
				phone.Unique = true
				object.Definition.Fields["Phone"] = phone
				update := &object.Definition.FlowRules[0].Steps[0].RecordUpdate
				update.InputAssignments = append(update.InputAssignments, storage.WorkflowFieldUpdate{Field: "Phone", LiteralValue: "batch"})
				org.Objects["Account"] = object
				runFlowChangedTransactionSource(t, machine, `
insert new List<Account>{new Account(Name='Target',Phone='L1'), new Account(Name='Target',Phone='L2')};
insert new Account(Name='Start');
System.assertEquals(2, [SELECT count() FROM Account WHERE Name='Target' AND Phone IN ('L1','L2')]);
System.assertEquals(1, [SELECT count() FROM Account WHERE Name='Caught']);`)
			}
		})
	}
}
