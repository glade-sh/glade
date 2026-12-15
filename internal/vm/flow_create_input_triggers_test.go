package vm

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// flowCreateInputVM has FC__c with a before-insert trigger that marks each
// row with its Trigger.new size and a before-save Flow that marks it 'F', and
// an after-save Account Flow with the given steps.
func flowCreateInputVM(t *testing.T, steps []storage.FlowStep) *VM {
	t.Helper()
	org := testDataOrg()
	org.Objects["FC__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "FC__c", KeyPrefix: "a05", Fields: map[string]storage.Field{
		"Name":        {APIName: "Name", Type: storage.FieldString},
		"Tag__c":      {APIName: "Tag__c", Type: storage.FieldString},
		"Mark__c":     {APIName: "Mark__c", Type: storage.FieldString},
		"FlowMark__c": {APIName: "FlowMark__c", Type: storage.FieldString},
	}, FlowRules: []storage.FlowRule{{
		Name: "FCBefore", Label: "FCBefore", Active: true, APIVersion: "62.0",
		TriggerType: "RecordBeforeSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "fieldUpdate", FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "FlowMark__c", LiteralValue: "F"}}}},
	}}}, Records: map[storage.ID]storage.Record{}}
	object := org.Objects["Account"]
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "AcctMakeFC", Label: "AcctMakeFC", Active: true, APIVersion: "62.0",
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: steps,
		Variables: []storage.FlowVariable{
			{Name: "a", DataType: "SObject", ObjectType: "FC__c"},
			{Name: "b", DataType: "SObject", ObjectType: "FC__c"},
			{Name: "col", DataType: "SObject", ObjectType: "FC__c", IsCollection: true},
		},
	}}
	org.Objects["Account"] = object
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	program, err := CompileAnonymous(`
for (FC__c r : Trigger.new) {
	r.Mark__c = 'T' + Trigger.new.size();
	if (r.Name == 'bad') {
		r.addError('BAD ROW');
	}
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "FCMark", Object: "FC__c", Timing: triggerTimingBefore, Operation: "insert", Program: program}); err != nil {
		t.Fatal(err)
	}
	return machine
}

func flowCreateInputFill(variable, name string) []storage.FlowStep {
	return []storage.FlowStep{
		{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Name" + variable, Target: variable + ".Name", Operator: "Assign", LiteralValue: name}},
		{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Tag" + variable, Target: variable + ".Tag__c", Operator: "Assign", LiteralValue: "X"}},
	}
}

func runFlowCreateInput(t *testing.T, machine *VM, source string) {
	t.Helper()
	program, err := CompileAnonymous(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A Create Records from a record variable fires the created object's Apex
// triggers and record-triggered Flows (NATIVE
// internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:2-3 fv_anon anonymous 62.0
// 67.0: OBS=FV v1:V:T1:F).
func TestFlowCreateFromRecordVariableFiresTriggers(t *testing.T) {
	steps := flowCreateInputFill("a", "v1")
	steps = append(steps, storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: "a"}})
	machine := flowCreateInputVM(t, steps)
	runFlowCreateInput(t, machine, `
insert new Account(Name = 'FV');
List<FC__c> r = [SELECT Name, Mark__c, FlowMark__c FROM FC__c ORDER BY Name];
System.assertEquals(1, r.size(), r);
System.assertEquals('T1', r[0].Mark__c, r);
System.assertEquals('F', r[0].FlowMark__c, r);
`)
}

// A Create Records from a record collection saves the collection with one
// insert: the trigger sees both rows in one Trigger.new, and the Flow runs
// (NATIVE internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:4-5 fc_anon
// anonymous 62.0 67.0: OBS=FC c1:C:T2:F c2:C:T2:F).
func TestFlowCreateFromRecordCollectionFiresTriggersOnce(t *testing.T) {
	steps := append(flowCreateInputFill("a", "c1"), flowCreateInputFill("b", "c2")...)
	steps = append(steps,
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AddA", Target: "col", Operator: "Add", SourceField: "a"}},
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AddB", Target: "col", Operator: "Add", SourceField: "b"}},
		storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: "col"}},
	)
	machine := flowCreateInputVM(t, steps)
	runFlowCreateInput(t, machine, `
insert new Account(Name = 'FC');
List<FC__c> r = [SELECT Name, Mark__c, FlowMark__c FROM FC__c ORDER BY Name];
System.assertEquals(2, r.size(), r);
for (FC__c x : r) {
	System.assertEquals('T2', x.Mark__c, r);
	System.assertEquals('F', x.FlowMark__c, r);
}
`)
}

// Control: a field-assignment Create Records fires the trigger.
func TestFlowCreateFromFieldAssignmentsFiresTriggers(t *testing.T) {
	machine := flowCreateInputVM(t, []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "f1"}}}}})
	runFlowCreateInput(t, machine, `
insert new Account(Name = 'FF');
List<FC__c> r = [SELECT Name, Mark__c, FlowMark__c FROM FC__c];
System.assertEquals(1, r.size(), r);
System.assertEquals('T1', r[0].Mark__c, r);
System.assertEquals('F', r[0].FlowMark__c, r);
`)
}

// The record-variable and record-collection Create Records of the
// interviews of one save batch share one insert per object, so a 200-row
// save stays within the DML statement limit and the created object's
// trigger sees the batch (NATIVE
// internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:10-11
// fb_anon anonymous 62.0 67.0: OBS=FB dml=2 rows=200 marks={T200}, the
// record-variable shape). The 2-row collection shape across 200 interviews
// is NATIVE-UNCAPTURED; triggers run in chunks of 200 rows.
func TestFlowCreateFromRecordInputBulkSaveSharesOneInsert(t *testing.T) {
	collection := append(flowCreateInputFill("a", "c1"), flowCreateInputFill("b", "c2")...)
	collection = append(collection,
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AddA", Target: "col", Operator: "Add", SourceField: "a"}},
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AddB", Target: "col", Operator: "Add", SourceField: "b"}},
		storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: "col"}},
	)
	for name, tc := range map[string]struct {
		steps []storage.FlowStep
		rows  int
	}{
		"variable":   {append(flowCreateInputFill("a", "v1"), storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: "a"}}), 200},
		"collection": {collection, 400},
	} {
		t.Run(name, func(t *testing.T) {
			machine := flowCreateInputVM(t, tc.steps)
			runFlowCreateInput(t, machine, `
List<Account> accounts = new List<Account>();
for (Integer i = 0; i < 200; i++) {
	accounts.add(new Account(Name = 'B' + i));
}
insert accounts;
System.assertEquals(2, Limits.getDmlStatements());
List<FC__c> r = [SELECT Mark__c, FlowMark__c FROM FC__c];
System.assertEquals(`+strconv.Itoa(tc.rows)+`, r.size());
for (FC__c x : r) {
	System.assertEquals('T200', x.Mark__c);
	System.assertEquals('F', x.FlowMark__c);
}
`)
		})
	}
}

func flowCreateInputBadCollection(fault bool) []storage.FlowStep {
	steps := append(flowCreateInputFill("a", "c1"), flowCreateInputFill("b", "bad")...)
	create := storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: "col"}}
	if fault {
		create.FaultBranch = []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "LogFault", ObjectName: "FC__c", InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "fault"}}}}}
	}
	return append(steps,
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AddA", Target: "col", Operator: "Add", SourceField: "a"}},
		storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "AddB", Target: "col", Operator: "Add", SourceField: "b"}},
		create,
	)
}

// A record collection whose second row fails saves its other rows: the
// insert is not all-or-none, the good row saves on the retry alone (T1), and
// the element's fault connector runs (NATIVE
// internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:6-7
// ff_anon anonymous 62.0 67.0: OBS=FF c1:C:T1:F fault:...).
func TestFlowCreateFromRecordCollectionPartialFailureFaultConnector(t *testing.T) {
	machine := flowCreateInputVM(t, flowCreateInputBadCollection(true))
	runFlowCreateInput(t, machine, `
insert new Account(Name = 'FF');
List<FC__c> r = [SELECT Name, Mark__c, FlowMark__c FROM FC__c ORDER BY Name];
System.assertEquals(2, r.size(), r);
System.assertEquals('c1', r[0].Name, r);
System.assertEquals('T1', r[0].Mark__c, r);
System.assertEquals('F', r[0].FlowMark__c, r);
System.assertEquals('fault', r[1].Name, r);
`)
}

// An unhandled Create Records fault from a row error on the created object
// (its trigger's addError) fails the triggering save with a catchable
// DmlException and saves nothing, for a record collection, a record
// variable and a field-assignment create (NATIVE
// internal/apextest/testdata/conformance/s043-flowcreate-fault/org.tsv:2-5
// fn_anon (collection), fa_anon (fields) anonymous 62.0 67.0: TYPE, MSG,
// ACC=0 FCN=0).
func TestFlowCreateUnhandledRowErrorIsCatchableDmlException(t *testing.T) {
	for name, steps := range map[string][]storage.FlowStep{
		"collection": flowCreateInputBadCollection(false),
		"variable":   append(flowCreateInputFill("a", "bad"), storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputReference: "a"}}),
		"fields":     {{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Mk", ObjectName: "FC__c", InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "bad"}}}}},
	} {
		t.Run(name, func(t *testing.T) {
			machine := flowCreateInputVM(t, steps)
			runFlowCreateInput(t, machine, `
try {
	insert new Account(Name = 'FN');
	System.assert(false, 'insert saved');
} catch (DmlException e) {
	System.assertEquals('FIELD_CUSTOM_VALIDATION_EXCEPTION', String.valueOf(e.getDmlType(0)), e.getMessage());
	System.assertEquals('We can\'t save this record because the “AcctMakeFC” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to create records: FIELD_CUSTOM_VALIDATION_EXCEPTION: BAD ROW. You can look up ExceptionCode values in the SOAP API Developer Guide.', e.getDmlMessage(0));
}
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'FN']);
System.assertEquals(0, [SELECT COUNT() FROM FC__c]);
`)
		})
	}
}
