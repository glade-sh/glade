package vm

import (
	"fmt"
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

// A Get Records after the create could observe the row, so each interview
// saves its own row before it: one insert, one trigger call per interview.
func TestAfterSaveFlowCreateBeforeLookupSavesPerInterview(t *testing.T) {
	machine := flowCreateBatchVM(t)
	flowCreateBatchSteps(machine, flowCreateBatchMake(storage.FlowRecordCreate{}),
		storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Find", ObjectName: "Child__c", StoreOutputAutomatically: true}})
	runNestedFlowAttribution(t, machine, fmt.Sprintf(flowCreateBatchCount, 1+200+200, 200))
}

// A created Id the flow reads keeps the per-row save.
func TestAfterSaveFlowCreateWithReadIDSavesPerInterview(t *testing.T) {
	machine := flowCreateBatchVM(t)
	flowCreateBatchSteps(machine, flowCreateBatchMake(storage.FlowRecordCreate{AssignRecordIDToReference: "NewChildId"}),
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Keep", Target: "Copy", SourceField: "NewChildId"}})
	runNestedFlowAttribution(t, machine, fmt.Sprintf(flowCreateBatchCount, 1+200+200, 200))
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
