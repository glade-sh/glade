package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// flowCreateBatchVM has an after-save Flow on Account that creates one
// Child__c per Account, and an after-insert trigger on Child__c that logs the
// size of each Trigger.new it sees as one Log__c row.
func flowCreateBatchVM(t *testing.T) *VM {
	t.Helper()
	org := testDataOrg()
	object := org.Objects["Account"]
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "AcctMakeChild", Label: "AcctMakeChild", Active: true,
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
			Name: "Make", ObjectName: "Child__c",
			InputAssignments: []storage.WorkflowFieldUpdate{
				{Field: "Name", SourceField: "$Record.Name"},
				{Field: "Acct__c", SourceField: "$Record.Id"},
			},
		}}},
	}}
	org.Objects["Account"] = object
	org.Objects["Child__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Child__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Name":    {APIName: "Name", Type: storage.FieldString},
		"Acct__c": {APIName: "Acct__c", Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"Account"}, RelationshipName: "Acct__r"},
	}}, Records: map[storage.ID]storage.Record{}}
	org.Objects["Log__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Log__c", KeyPrefix: "a02", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString},
	}}, Records: map[storage.ID]storage.Record{}}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	program, err := CompileAnonymous(`
insert new Log__c(Name = String.valueOf(Trigger.new.size()));
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "ChildLog", Object: "Child__c", Timing: triggerTimingAfter, Operation: "insert", Program: program}); err != nil {
		t.Fatal(err)
	}
	return machine
}

// NATIVE-UNCAPTURED: no conformance row pins Limits for a record-triggered
// Flow's Create Records (none of the bulk or limit fixtures ships one).
// Documented Salesforce behavior ("Flow Bulkification in Transactions",
// Salesforce Help): the interviews of one save batch run together, and each
// Create Records element performs one DML statement for all of them. A
// 200-row insert whose after-save Flow creates one record per row uses 1 DML
// statement and 200 DML rows for the creates, and the created object's
// triggers run once for the 200 rows.
func TestAfterSaveFlowCreatesSaveAsOneDMLPerBatch(t *testing.T) {
	machine := flowCreateBatchVM(t)
	runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>();
for (Integer i = 0; i < 200; i++) {
	a.add(new Account(Name = 'Bulk' + i));
}
Integer statements = Limits.getDmlStatements();
Integer rows = Limits.getDmlRows();
insert a;
// The Account insert, the Flow's one Child__c insert, and the trigger's one
// Log__c insert.
System.assertEquals(statements + 3, Limits.getDmlStatements());
System.assertEquals(rows + 200 + 200 + 1, Limits.getDmlRows());
System.assertEquals(200, [SELECT COUNT() FROM Child__c]);
List<Log__c> logs = [SELECT Name FROM Log__c];
System.assertEquals(1, logs.size(), logs);
System.assertEquals('200', logs[0].Name);
Set<Id> accounts = new Map<Id, Account>(a).keySet();
for (Child__c c : [SELECT Name, Acct__c FROM Child__c]) {
	System.assert(accounts.contains(c.Acct__c), c);
}
`)
}

// A 201-row insert is two chunks of the save: each chunk's interviews create
// their records with one statement, and the trigger runs once per chunk.
func TestAfterSaveFlowCreatesSaveOncePerChunk(t *testing.T) {
	machine := flowCreateBatchVM(t)
	runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>();
for (Integer i = 0; i < 201; i++) {
	a.add(new Account(Name = 'Bulk' + i));
}
insert a;
System.assertEquals(201, [SELECT COUNT() FROM Child__c]);
Set<String> sizes = new Set<String>();
for (Log__c l : [SELECT Name FROM Log__c]) {
	sizes.add(l.Name);
}
System.assertEquals(new Set<String>{'200', '1'}, sizes);
System.assertEquals(2, [SELECT COUNT() FROM Log__c]);
`)
}

// An insert in the engine running the save's automation (a workflow rule's
// Task) and the Flow creator's insert of a Task draw Ids from one sequence.
// Both Tasks of each Account exist, with distinct Ids.
func TestWorkflowTaskAndFlowCreateTaskDrawUniqueIDs(t *testing.T) {
	for _, tc := range []struct {
		name   string
		create storage.FlowRecordCreate
	}{
		// Staged with the batch and saved after the interviews.
		{"batched", storage.FlowRecordCreate{Name: "MakeTask", ObjectName: "Task"}},
		// Not batchable (its output is stored), so saved by the element at once.
		{"immediate", storage.FlowRecordCreate{Name: "MakeTask", ObjectName: "Task", StoreOutputAutomatically: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testDataOrg()
			storage.EnsureStandardObject(&org, "Task")
			object := org.Objects["Account"]
			object.Definition.WorkflowRules = []storage.WorkflowRule{{
				Name: "FollowUp", Active: true,
				Tasks: []storage.WorkflowTask{{Name: "FollowUpTask", Subject: "Workflow", Status: "Not Started", Priority: "Normal"}},
			}}
			create := tc.create
			create.InputAssignments = []storage.WorkflowFieldUpdate{
				{Field: "Subject", LiteralValue: "Flow"},
				{Field: "WhatId", SourceField: "$Record.Id"},
			}
			object.Definition.FlowRules = []storage.FlowRule{{
				Name: "AcctMakeTask", Label: "AcctMakeTask", Active: true,
				TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: create}},
			}}
			org.Objects["Account"] = object
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>{new Account(Name = 'One'), new Account(Name = 'Two')};
insert a;
List<Task> tasks = [SELECT Id, Subject, WhatId FROM Task];
System.assertEquals(4, tasks.size(), tasks);
System.assertEquals(4, new Map<Id, Task>(tasks).size(), tasks);
for (Account acct : a) {
	System.assertEquals(1, [SELECT COUNT() FROM Task WHERE WhatId = :acct.Id AND Subject = 'Workflow']);
	System.assertEquals(1, [SELECT COUNT() FROM Task WHERE WhatId = :acct.Id AND Subject = 'Flow']);
}
`)
		})
	}
}

// A trigger on the Flow-created object that queries runs once for the
// batch, so a 200-row save spends one SOQL query on it, not 200 (the
// per-row creates threw Too many SOQL queries: 101). NATIVE-UNCAPTURED:
// documented Flow bulkification, as above.
func TestAfterSaveFlowCreatesRunQueryingTriggerOncePerBatch(t *testing.T) {
	machine := flowCreateBatchVM(t)
	program, err := CompileAnonymous(`
Integer n = [SELECT COUNT() FROM Account WHERE Id IN (SELECT Acct__c FROM Child__c WHERE Id IN :Trigger.new)];
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "ChildQuery", Object: "Child__c", Timing: triggerTimingAfter, Operation: "insert", Program: program}); err != nil {
		t.Fatal(err)
	}
	runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>();
for (Integer i = 0; i < 200; i++) {
	a.add(new Account(Name = 'Bulk' + i));
}
Integer queries = Limits.getQueries();
insert a;
System.assertEquals(queries + 1, Limits.getQueries());
System.assertEquals(1, [SELECT COUNT() FROM Log__c]);
`)
}

// flowCreateBatchSteps replaces the Account Flow's steps.
func flowCreateBatchSteps(machine *VM, steps ...storage.FlowStep) {
	object := machine.Org.Objects["Account"]
	object.Definition.FlowRules[0].Steps = steps
	machine.Org.Objects["Account"] = object
}

func flowCreateBatchMake(create storage.FlowRecordCreate) storage.FlowStep {
	create.Name, create.ObjectName = "Make", "Child__c"
	create.InputAssignments = []storage.WorkflowFieldUpdate{
		{Field: "Name", SourceField: "$Record.Name"},
		{Field: "Acct__c", SourceField: "$Record.Id"},
	}
	return storage.FlowStep{Kind: "recordCreate", RecordCreate: create}
}

const flowCreateBatchCount = `
List<Account> a = new List<Account>();
for (Integer i = 0; i < 200; i++) {
	a.add(new Account(Name = 'Bulk' + i));
}
Integer statements = Limits.getDmlStatements();
insert a;
System.assertEquals(statements + %d, Limits.getDmlStatements());
System.assertEquals(200, [SELECT COUNT() FROM Child__c]);
System.assertEquals(%d, [SELECT COUNT() FROM Log__c]);
`

// A created Id that the flow stores but never reads still batches.
func TestAfterSaveFlowCreateWithUnreadIDOutputBatches(t *testing.T) {
	for name, create := range map[string]storage.FlowRecordCreate{
		"assign": {AssignRecordIDToReference: "NewChildId"},
		"auto":   {StoreOutputAutomatically: true},
	} {
		t.Run(name, func(t *testing.T) {
			machine := flowCreateBatchVM(t)
			flowCreateBatchSteps(machine, flowCreateBatchMake(create))
			runNestedFlowAttribution(t, machine, fmt.Sprintf(flowCreateBatchCount, 3, 1))
		})
	}
}

// A Get Records after the create could observe the row, so all interviews stop
// before it, and their rows save with one insert and one trigger call. Uncaptured
// for this pair; Salesforce runs a Get and an Update of many interviews that way
// (NATIVE flow_batch_visits/org.tsv:2-5 istest 50.0 62.0 67.0 68.0).
func TestAfterSaveFlowCreateBeforeLookupSavesOnce(t *testing.T) {
	machine := flowCreateBatchVM(t)
	flowCreateBatchSteps(machine, flowCreateBatchMake(storage.FlowRecordCreate{}),
		storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Find", ObjectName: "Child__c", StoreOutputAutomatically: true}})
	runNestedFlowAttribution(t, machine, fmt.Sprintf(flowCreateBatchCount, 3, 1))
}

// A created Id that the flow reads also comes from one insert for all rows.
func TestAfterSaveFlowCreateWithReadIDSavesOnce(t *testing.T) {
	machine := flowCreateBatchVM(t)
	flowCreateBatchSteps(machine, flowCreateBatchMake(storage.FlowRecordCreate{AssignRecordIDToReference: "NewChildId"}),
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Keep", Target: "Copy", SourceField: "NewChildId"}})
	runNestedFlowAttribution(t, machine, fmt.Sprintf(flowCreateBatchCount, 3, 1))
}

// flowCreateBatchAddRule adds a second after-save Account Flow that runs
// after AcctMakeChild on each record.
func flowCreateBatchAddRule(machine *VM, rule storage.FlowRule) {
	object := machine.Org.Objects["Account"]
	object.Definition.FlowRules[0].TriggerOrder = 10
	rule.Label, rule.Active = rule.Name, true
	rule.TriggerType, rule.RecordTriggerType, rule.TriggerOrder = "RecordAfterSave", "Create", 20
	object.Definition.FlowRules = append(object.Definition.FlowRules, rule)
	machine.Org.Objects["Account"] = object
}

// A staged row that fails when a later flow's Get Records saves it is the
// staging flow's own fault: the later element's fault connector does not
// handle it (the save fails), and the trigger exception names
// AcctMakeChild, the staging flow, as when the row saved inside its own
// interview. NATIVE-UNCAPTURED: no row pins a staged create; native Create
// Records faults its own interview (nested-flow-partial/org.tsv:18-21 pins
// the per-interview message).
func TestAfterSaveFlowStagedCreateFailureEscapesOtherFlowFaultConnector(t *testing.T) {
	machine := flowCreateBatchVM(t)
	program, err := CompileAnonymous(`throw new IllegalArgumentException('child refused');`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "ChildRefuse", Object: "Child__c", Timing: triggerTimingBefore, Operation: "insert", Program: program}); err != nil {
		t.Fatal(err)
	}
	flowCreateBatchAddRule(machine, storage.FlowRule{Name: "AcctZGuard", Steps: []storage.FlowStep{{
		Kind:         "recordLookup",
		RecordLookup: storage.FlowRecordLookup{Name: "FindLog", ObjectName: "Log__c", StoreOutputAutomatically: true},
		FaultBranch: []storage.FlowStep{{
			Kind:         "recordLookup",
			RecordLookup: storage.FlowRecordLookup{Name: "FindLogAgain", ObjectName: "Log__c", StoreOutputAutomatically: true},
		}},
	}}})
	runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>{new Account(Name = 'F0'), new Account(Name = 'F1')};
String message;
try {
	insert a;
} catch (DmlException e) {
	message = e.getMessage();
}
System.assertNotEquals(null, message, 'the staged create failure was handled by another flow');
System.assert(message.contains('AcctMakeChild'), message);
System.assert(!message.contains('AcctZGuard'), message);
System.assert(message.contains('child refused'), message);
System.assertEquals(0, [SELECT COUNT() FROM Account]);
System.assertEquals(0, [SELECT COUNT() FROM Child__c]);
`)
}

// Two staged creates on different objects both fail. The reported fault is
// the first failing row in interview order, then element order, as when each
// interview saved its own rows: the Child__c rows save first as one batch,
// but an earlier interview's Other__c failure still wins. NATIVE-UNCAPTURED:
// no conformance row pins the fault order of staged Flow creates.
func TestAfterSaveFlowCreatesReportFirstFaultInInterviewOrder(t *testing.T) {
	for _, tc := range []struct {
		name, childFails, otherFails, want, notWant string
	}{
		// Rows stage A.Child, A.Other, B.Child, B.Other: A.Other fails first.
		{"later object first", "B", "A", "other fails", "child fails"},
		// A.Child fails first.
		{"earlier object first", "A", "B", "child fails", "other fails"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := flowCreateBatchVM(t)
			machine.Org.Objects["Other__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Other__c", KeyPrefix: "a03", Fields: map[string]storage.Field{
				"Name": {APIName: "Name", Type: storage.FieldString},
			}}, Records: map[storage.ID]storage.Record{}}
			flowCreateBatchSteps(machine, flowCreateBatchMake(storage.FlowRecordCreate{}),
				storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
					Name: "MakeOther", ObjectName: "Other__c",
					InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", SourceField: "$Record.Name"}},
				}})
			for object, fails := range map[string][2]string{"Child__c": {tc.childFails, "child fails"}, "Other__c": {tc.otherFails, "other fails"}} {
				program, err := CompileAnonymous(fmt.Sprintf(`
for (SObject s : Trigger.new) {
	if ((String) s.get('Name') == '%s') {
		s.addError('%s');
	}
}
`, fails[0], fails[1]))
				if err != nil {
					t.Fatal(err)
				}
				if err := machine.RegisterTrigger(Trigger{Name: object + "Reject", Object: object, Timing: triggerTimingBefore, Operation: "insert", Program: program}); err != nil {
					t.Fatal(err)
				}
			}
			program, err := CompileAnonymous(`insert new List<Account>{new Account(Name = 'A'), new Account(Name = 'B')};`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = machine.Execute(program)
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), tc.notWant) {
				t.Fatalf("insert fault = %v, want %q", err, tc.want)
			}
			runNestedFlowAttribution(t, machine, `
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name IN ('A', 'B')]);
System.assertEquals(0, [SELECT COUNT() FROM Child__c]);
System.assertEquals(0, [SELECT COUNT() FROM Other__c]);
`)
		})
	}
}

// flowCreateBatchAddNamedRule (harvested from rel042-r6 9b99579) adds an after-save Flow to the Account Flows. Rules
// of one trigger order run by name, so it runs after AcctMakeChild.
func flowCreateBatchAddNamedRule(machine *VM, rule storage.FlowRule) {
	rule.Label, rule.Active, rule.TriggerType = rule.Name, true, "RecordAfterSave"
	if rule.RecordTriggerType == "" {
		rule.RecordTriggerType = "Create"
	}
	object := machine.Org.Objects["Account"]
	object.Definition.FlowRules = append(object.Definition.FlowRules, rule)
	machine.Org.Objects["Account"] = object
}

// flowCreateBatchSeen adds Seen__c, whose Name records how many Child__c rows
// the Apex that saved it could query, and registers a trigger on object.
func flowCreateBatchSeen(t *testing.T, machine *VM, object string, timing string, operation string, source string) {
	t.Helper()
	if _, ok := machine.Org.Objects["Seen__c"]; !ok {
		machine.Org.Objects["Seen__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Seen__c", KeyPrefix: "a03", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString},
		}}, Records: map[storage.ID]storage.Record{}}
	}
	program, err := CompileAnonymous(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: object + "Seen", Object: object, Timing: timing, Operation: operation, Program: program}); err != nil {
		t.Fatal(err)
	}
}

// An earlier interview's staged row that fails while a later Flow's element
// runs is the staging interview's own fault, as when the row saved at once:
// the later element's fault connector does not handle it, the error names
// the staging Flow, and the partial save fails every row with nothing
// committed. Envelope per NATIVE
// internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:18-21
// anonymous 50.0 62.0 67.0 68.0.
func TestStagedFlowCreateFailureFaultsItsOwnFlow(t *testing.T) {
	lookup := storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Find", ObjectName: "Child__c", StoreOutputAutomatically: true}}
	faulted := lookup
	faulted.FaultBranch = []storage.FlowStep{{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Handled", Target: "Handled", LiteralValue: "yes"}}}
	for name, step := range map[string]storage.FlowStep{
		"fault connector":    faulted,
		"no fault connector": lookup,
	} {
		t.Run(name, func(t *testing.T) {
			machine := nestedFlowTriggerExceptionVM(t)
			flowCreateBatchAddNamedRule(machine, storage.FlowRule{Name: "AcctZLookup", RecordTriggerType: "CreateAndUpdate", Steps: []storage.FlowStep{step}})
			runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>{new Account(Name = 'Ok1'), new Account(Name = 'EXC2'), new Account(Name = 'Ok3')};
List<Database.SaveResult> r = Database.insert(a, false);
`+nestedFlowTriggerExceptionEnvelope+`
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name IN ('Ok1', 'EXC2', 'Ok3')]);
System.assertEquals(0, [SELECT COUNT() FROM Child__c]);
`)
		})
	}
}

// A later Flow without steps (a decision-routed rule, or plain lookups and
// updates) runs its Get Records after the earlier Flow's staged create is
// saved, so it finds the created record, as when the create saved at once: a
// later flow's Get Records counts an earlier flow's created record (NATIVE
// flow_core/ordering.json F1_001 62.0 67.0 68.0).
func TestLaterFlowWithoutStepsSeesStagedCreate(t *testing.T) {
	find := storage.FlowRecordLookup{Name: "Find", ObjectName: "Child__c", GetFirstRecordOnly: true, StoreOutputAutomatically: true, Criteria: []storage.WorkflowCriteriaItem{
		{Field: "Acct__c", Operation: "equals", SourceField: "Id"},
	}}
	update := storage.WorkflowFieldUpdate{Field: "Description", SourceField: "Find.Name"}
	for name, rule := range map[string]storage.FlowRule{
		"plain":    {Name: "AcctNameFromChild", RecordLookups: []storage.FlowRecordLookup{find}, FieldUpdates: []storage.WorkflowFieldUpdate{update}},
		"decision": {Name: "AcctNameFromChild", Branches: []storage.FlowBranch{{Name: "Always", Default: true, RecordLookups: []storage.FlowRecordLookup{find}, FieldUpdates: []storage.WorkflowFieldUpdate{update}}}},
	} {
		t.Run(name, func(t *testing.T) {
			machine := flowCreateBatchVM(t)
			flowCreateBatchAddNamedRule(machine, rule)
			runNestedFlowAttribution(t, machine, `
Account a = new Account(Name = 'One');
insert a;
System.assertEquals('One', [SELECT Description FROM Account WHERE Id = :a.Id].Description);
System.assertEquals(1, [SELECT COUNT() FROM Child__c]);
`)
		})
	}
}

// A later Flow's Create Records that saves at once (its Id is read) runs the
// created record's triggers after the earlier Flow's staged create is saved,
// so a trigger query sees it, as when each create saved at once.
func TestImmediateFlowCreateTriggerSeesStagedCreate(t *testing.T) {
	machine := flowCreateBatchVM(t)
	flowCreateBatchSeen(t, machine, "Seen__c", triggerTimingBefore, "insert", `
for (Seen__c s : Trigger.new) {
	s.Name = String.valueOf([SELECT COUNT() FROM Child__c]);
}
`)
	flowCreateBatchAddNamedRule(machine, storage.FlowRule{Name: "AcctSeen", Steps: []storage.FlowStep{
		{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "MakeSeen", ObjectName: "Seen__c", AssignRecordIDToReference: "SeenId",
			InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "unset"}}}},
		{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Keep", Target: "Copy", SourceField: "SeenId"}},
	}})
	runNestedFlowAttribution(t, machine, `
insert new Account(Name = 'One');
System.assertEquals('1', [SELECT Name FROM Seen__c].Name);
`)
}

// A later Flow's write to its source record runs the Account update triggers
// again; they run after the earlier Flow's staged create is saved, so a
// trigger query sees it, as when the create saved at once.
func TestRefiredUpdateTriggerSeesStagedCreate(t *testing.T) {
	machine := flowCreateBatchVM(t)
	flowCreateBatchSeen(t, machine, "Account", triggerTimingAfter, "update", `
insert new Seen__c(Name = String.valueOf([SELECT COUNT() FROM Child__c]));
`)
	flowCreateBatchAddNamedRule(machine, storage.FlowRule{Name: "AcctTouch", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "Touched"}}})
	runNestedFlowAttribution(t, machine, `
Account a = new Account(Name = 'One');
insert a;
System.assertEquals('Touched', [SELECT Description FROM Account WHERE Id = :a.Id].Description);
System.assertEquals('1', [SELECT Name FROM Seen__c].Name);
System.assertEquals(1, [SELECT COUNT() FROM Child__c]);
`)
}

// A decision-routed later flow (branches with no steps) runs its Get Records
// outside applyFlowStep. It still sees the row an earlier flow of the save
// staged: a later flow's Get Records counts an earlier flow's created record
// (NATIVE flow_core/ordering.json F1_001 62.0 67.0 68.0; r6c-probes
// org.tsv:14-17 p4_anon, p4d_anon 62.0 67.0: a decision on the later flow's
// Get Records takes the hit path).
func TestAfterSaveDecisionRoutedLaterFlowSeesStagedCreate(t *testing.T) {
	machine := flowCreateBatchVM(t)
	org := machine.Org
	org.Objects["Seen__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Seen__c", KeyPrefix: "a03", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString},
	}}, Records: map[storage.ID]storage.Record{}}
	object := org.Objects["Account"]
	object.Definition.FlowRules[0].TriggerOrder = 1
	object.Definition.FlowRules = append(object.Definition.FlowRules, storage.FlowRule{
		Name: "AcctSeeChild", Label: "AcctSeeChild", Active: true, TriggerOrder: 2,
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Branches: []storage.FlowBranch{{
			Name: "Always", Default: true,
			RecordLookups: []storage.FlowRecordLookup{{
				Name: "Find", ObjectName: "Child__c", GetFirstRecordOnly: true, StoreOutputAutomatically: true,
				Criteria: []storage.WorkflowCriteriaItem{{Field: "Acct__c", Operation: "equals", SourceField: "Id"}},
			}},
			RecordCreates: []storage.FlowRecordCreate{{
				Name: "Note", ObjectName: "Seen__c",
				InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", SourceField: "Find.Name"}},
			}},
		}},
	})
	org.Objects["Account"] = object
	runNestedFlowAttribution(t, machine, `
insert new List<Account>{new Account(Name = 'One'), new Account(Name = 'Two')};
System.assertEquals(2, [SELECT COUNT() FROM Child__c]);
Set<String> seen = new Set<String>();
for (Seen__c s : [SELECT Name FROM Seen__c]) {
	seen.add(s.Name);
}
System.assertEquals(new Set<String>{'One', 'Two'}, seen);
`)
}

// A later flow's create that saves at once (its Id is read) runs its
// object's triggers, which see the row an earlier flow staged (NATIVE
// r6c-probes org.tsv:2-5 p1_anon, p1n_anon 62.0 67.0: seen=1).
func TestAfterSaveImmediateCreateTriggerSeesStagedCreate(t *testing.T) {
	machine := flowCreateBatchVM(t)
	org := machine.Org
	org.Objects["Seen__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Seen__c", KeyPrefix: "a03", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString},
	}}, Records: map[storage.ID]storage.Record{}}
	object := org.Objects["Account"]
	object.Definition.FlowRules[0].TriggerOrder = 1
	object.Definition.FlowRules = append(object.Definition.FlowRules, storage.FlowRule{
		Name: "AcctNoteNow", Label: "AcctNoteNow", Active: true, TriggerOrder: 2,
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{
			{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
				Name: "Note", ObjectName: "Seen__c", AssignRecordIDToReference: "SeenId",
				InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "x"}},
			}},
			{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Keep", Target: "Copy", SourceField: "SeenId"}},
		},
	})
	org.Objects["Account"] = object
	program, err := CompileAnonymous(`
for (Seen__c s : Trigger.new) {
	s.Name = String.valueOf([SELECT COUNT() FROM Child__c]);
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "SeenCount", Object: "Seen__c", Timing: triggerTimingBefore, Operation: "insert", Program: program}); err != nil {
		t.Fatal(err)
	}
	runNestedFlowAttribution(t, machine, `
insert new Account(Name = 'One');
System.assertEquals('1', [SELECT Name FROM Seen__c].Name);
`)
}

// A Flow self-update after a staged create re-fires the Account update
// triggers, which see the created rows: 1 for a single save and 3 for a bulk
// of 3, in both the before and after triggers (NATIVE r6c-probes
// org.tsv:6-9 p2_anon, p2b_anon 62.0 67.0).
func TestAfterSaveSelfUpdateRefireSeesStagedCreates(t *testing.T) {
	for _, size := range []int{1, 3} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			machine := flowCreateBatchVM(t)
			org := machine.Org
			org.Objects["Seen__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Seen__c", KeyPrefix: "a03", Fields: map[string]storage.Field{
				"Name": {APIName: "Name", Type: storage.FieldString},
			}}, Records: map[storage.ID]storage.Record{}}
			object := org.Objects["Account"]
			rule := &object.Definition.FlowRules[0]
			rule.Variables = []storage.FlowVariable{{Name: "uv", DataType: "SObject", ObjectType: "Account"}}
			rule.Steps = append(rule.Steps,
				storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AsgId", Target: "uv.Id", Operator: "Assign", SourceField: "$Record.Id"}},
				storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AsgDesc", Target: "uv.Description", Operator: "Assign", LiteralValue: "p2"}},
				storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Upd", ObjectName: "Account", InputReference: "uv"}},
			)
			org.Objects["Account"] = object
			program, err := CompileAnonymous(`
List<Seen__c> l = new List<Seen__c>();
for (Account a : Trigger.new) {
	Integer n = [SELECT COUNT() FROM Child__c];
	l.add(new Seen__c(Name = (Trigger.isBefore ? 'B-' : 'A-') + n));
}
insert l;
`)
			if err != nil {
				t.Fatal(err)
			}
			for _, timing := range []string{triggerTimingBefore, triggerTimingAfter} {
				if err := machine.RegisterTrigger(Trigger{Name: "AcctRefire" + timing, Object: "Account", Timing: timing, Operation: "update", Program: program}); err != nil {
					t.Fatal(err)
				}
			}
			runNestedFlowAttribution(t, machine, fmt.Sprintf(`
List<Account> a = new List<Account>();
for (Integer i = 0; i < %[1]d; i++) {
	a.add(new Account(Name = 'P2'));
}
insert a;
System.assertEquals(%[1]d, [SELECT COUNT() FROM Child__c]);
System.assertEquals(%[1]d, [SELECT COUNT() FROM Seen__c WHERE Name = 'A-%[1]d'], [SELECT Name FROM Seen__c]);
System.assertEquals(%[1]d, [SELECT COUNT() FROM Seen__c WHERE Name = 'B-%[1]d'], [SELECT Name FROM Seen__c]);
`, size))
		})
	}
}

// A later Flow's Create Records from a record variable or a record
// collection joins the save batch after the earlier Flow's staged create,
// so the created rows' trigger query sees that row (NATIVE
// r6c-probes org.tsv:2-5 p1_anon, p1n_anon 62.0 67.0: seen=1).
func TestFlowCreateFromRecordInputTriggerSeesStagedCreate(t *testing.T) {
	for name, input := range map[string]string{"variable": "sv", "collection": "svs"} {
		t.Run(name, func(t *testing.T) {
			machine := flowCreateBatchVM(t)
			flowCreateBatchSeen(t, machine, "Seen__c", triggerTimingBefore, "insert", `
for (Seen__c s : Trigger.new) {
	s.Name = String.valueOf([SELECT COUNT() FROM Child__c]);
}
`)
			steps := []storage.FlowStep{
				{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "SetName", Target: "sv.Name", Operator: "Assign", LiteralValue: "unset"}},
			}
			if input == "svs" {
				steps = append(steps, storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AddSeen", Target: "svs", Operator: "Add", SourceField: "sv"}})
			}
			steps = append(steps, storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "MakeSeen", ObjectName: "Seen__c", InputReference: input}})
			flowCreateBatchAddNamedRule(machine, storage.FlowRule{Name: "AcctSeenInput", Steps: steps, Variables: []storage.FlowVariable{
				{Name: "sv", DataType: "SObject", ObjectType: "Seen__c"},
				{Name: "svs", DataType: "SObject", ObjectType: "Seen__c", IsCollection: true},
			}})
			runNestedFlowAttribution(t, machine, `
insert new Account(Name = 'One');
System.assertEquals(1, [SELECT COUNT() FROM Child__c]);
System.assertEquals('1', [SELECT Name FROM Seen__c].Name);
`)
		})
	}
}
