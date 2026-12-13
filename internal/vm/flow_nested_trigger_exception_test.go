package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// nestedFlowTriggerExceptionVM mirrors the nested-flow-partial capture: the
// after-save Flow AcctMakeChild (create and update) of every Account creates
// a Child__c named after the Account, and the before-insert trigger
// ChildGuard throws for a child whose Name starts with EXC.
func nestedFlowTriggerExceptionVM(t *testing.T) *VM {
	t.Helper()
	org := testDataOrg()
	object := org.Objects["Account"]
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "AcctMakeChild", Label: "AcctMakeChild", Active: true,
		TriggerType: "RecordAfterSave", RecordTriggerType: "CreateAndUpdate",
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
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	// Line 4 is the throw, as in the captured ChildGuard.trigger.
	program, err := CompileAnonymous(`
for (Child__c c : Trigger.new) {
    if (c.Name != null && c.Name.startsWith('EXC')) {
        throw new System.MathException('guard boom');
    }
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "ChildGuard", Object: "Child__c", Timing: triggerTimingBefore, Operation: "insert", Program: program}); err != nil {
		t.Fatal(err)
	}
	return machine
}

// nestedFlowTriggerExceptionEnvelope asserts the full error of each row: the
// Flow text wraps the trigger exception, the code is
// CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY and no field is named.
const nestedFlowTriggerExceptionEnvelope = `
String want = 'We can\'t save this record because the “AcctMakeChild” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to create records: CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY: ChildGuard: execution of BeforeInsert\n\ncaused by: System.MathException: guard boom\n\nTrigger.ChildGuard: line 4, column 1. You can look up ExceptionCode values in the SOAP API Developer Guide. Error ID: ';
System.assertEquals(3, r.size());
for (Integer i = 0; i < 3; i++) {
	System.assert(!r[i].isSuccess(), 'row ' + i + ' saved');
	System.assertEquals(1, r[i].getErrors().size(), r[i].getErrors());
	Database.Error e = r[i].getErrors()[0];
	System.assertEquals(StatusCode.CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, e.getStatusCode());
	System.assert(e.getMessage().startsWith(want), e.getMessage());
	System.assertEquals(0, e.getFields().size(), e.getFields());
}
`

// NATIVE all rows fail, nothing commits
// internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:18-21
// anonymous 50.0 62.0 67.0 68.0 (exc_upd_false): a trigger exception on a
// Flow-created child in a partial update fails every row of the save with
// the same error, rolls the save back and retries nothing.
func TestNestedFlowChildTriggerExceptionFailsWholePartialUpdate(t *testing.T) {
	t.Skip("record-triggered Flow Create Records does not fire Apex triggers on the created record yet (dml executeFlowRecordCreateRecord inserts without them)")
	machine := nestedFlowTriggerExceptionVM(t)
	runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>{new Account(Name = 'Seed1'), new Account(Name = 'Seed2'), new Account(Name = 'Seed3')};
insert a;
List<Account> u = new List<Account>{new Account(Id = a[0].Id, Name = 'Upd1'), new Account(Id = a[1].Id, Name = 'EXC2'), new Account(Id = a[2].Id, Name = 'Upd3')};
List<Database.SaveResult> r = Database.update(u, false);
`+nestedFlowTriggerExceptionEnvelope+`
List<String> names = new List<String>();
for (Account x : [SELECT Name FROM Account WHERE Id IN :a ORDER BY Name]) names.add(x.Name);
System.assertEquals(new List<String>{'Seed1', 'Seed2', 'Seed3'}, names);
List<String> kids = new List<String>();
for (Child__c c : [SELECT Name FROM Child__c ORDER BY Name]) kids.add(c.Name);
System.assertEquals(new List<String>{'Seed1', 'Seed2', 'Seed3'}, kids);
`)
}

// SYNTHETIC insert counterpart of exc_upd_false (the captured exc_ins_false
// rows left nothing to clean and are not in the copied org.tsv). Error
// envelope per NATIVE internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:18-21
// anonymous 50.0 62.0 67.0 68.0: every row fails, no Account or child commits.
func TestNestedFlowChildTriggerExceptionFailsWholePartialInsert(t *testing.T) {
	t.Skip("record-triggered Flow Create Records does not fire Apex triggers on the created record yet (dml executeFlowRecordCreateRecord inserts without them)")
	machine := nestedFlowTriggerExceptionVM(t)
	runNestedFlowAttribution(t, machine, `
List<Account> a = new List<Account>{new Account(Name = 'Ok1'), new Account(Name = 'EXC2'), new Account(Name = 'Ok3')};
List<Database.SaveResult> r = Database.insert(a, false);
`+nestedFlowTriggerExceptionEnvelope+`
for (Integer i = 0; i < 3; i++) {
	System.assertEquals(null, r[i].getId());
}
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name IN ('Ok1', 'EXC2', 'Ok3')]);
System.assertEquals(0, [SELECT COUNT() FROM Child__c]);
`)
}
