package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// nestedFlowPartialVM mirrors the nested-flow-partial capture: the after-save
// Flow AcctMakeChild (create and update) of every Account creates a Child__c
// named after it, the Child__c after-save Flow ChildMakeLeaf creates a
// Leaf__c named after the child, and a Leaf__c before-insert trigger rejects a
// leaf whose Name starts with Bad ('leaf name is bad').
func nestedFlowPartialVM(t *testing.T) *VM {
	t.Helper()
	org := testDataOrg()
	object := org.Objects["Account"]
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "AcctMakeChild", Label: "AcctMakeChild", Active: true, APIVersion: "62.0",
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
	}, FlowRules: []storage.FlowRule{{
		Name: "ChildMakeLeaf", Label: "ChildMakeLeaf", Active: true, APIVersion: "62.0",
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
			Name: "MakeLeaf", ObjectName: "Leaf__c",
			InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", SourceField: "$Record.Name"}},
		}}},
	}}}, Records: map[storage.ID]storage.Record{}}
	org.Objects["Leaf__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Leaf__c", KeyPrefix: "a02", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString},
	}}, Records: map[storage.ID]storage.Record{}}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	program, err := CompileAnonymous(`
for (Leaf__c l : Trigger.new) {
	if (l.Name != null && l.Name.startsWith('Bad')) {
		l.addError('leaf name is bad');
	}
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "LeafGuard", Object: "Leaf__c", Timing: triggerTimingBefore, Operation: "insert", Program: program}); err != nil {
		t.Fatal(err)
	}
	return machine
}

// nestedFlowPartialMessage is the captured row message: the outer Flow's
// envelope wraps the inner Flow's, which wraps the leaf's row error.
const nestedFlowPartialMessage = `String msg = 'We can\'t save this record because the “AcctMakeChild” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to create records: FIELD_CUSTOM_VALIDATION_EXCEPTION: We can\'t save this record because the “ChildMakeLeaf” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to create records: FIELD_CUSTOM_VALIDATION_EXCEPTION: leaf name is bad. You can look up ExceptionCode values in the SOAP API Developer Guide.. You can look up ExceptionCode values in the SOAP API Developer Guide.';
`

// nestedFlowPartialState renders the STATE lines of the capture for the
// accounts in ids.
const nestedFlowPartialState = `
String state(Id id, Integer i) {
	List<Account> a = [SELECT Name FROM Account WHERE Id = :id];
	String s = 'STATE' + i + ' acct=' + (a.isEmpty() ? 'absent' : a[0].Name) + ' children=(';
	List<String> kids = new List<String>();
	for (Child__c c : [SELECT Name FROM Child__c WHERE Acct__c = :id ORDER BY Name]) kids.add(c.Name);
	s += String.join(kids, ', ') + ') leaves=';
	for (String k : kids) s += k + ':' + [SELECT COUNT() FROM Leaf__c WHERE Name = :k] + ',';
	return s;
}
`

func nestedFlowPartialSeed() string {
	return `
List<Account> seed = new List<Account>{new Account(Name = 'Seed1'), new Account(Name = 'Seed2'), new Account(Name = 'Seed3')};
insert seed;
`
}

const nestedFlowPartialRowCheck = `
System.assertEquals(3, r.size());
System.assert(r[0].isSuccess(), r[0].getErrors());
System.assert(r[2].isSuccess(), r[2].getErrors());
System.assert(!r[1].isSuccess(), 'row 1 saved');
System.assertEquals(1, r[1].getErrors().size(), r[1].getErrors());
System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, r[1].getErrors()[0].getStatusCode());
System.assertEquals(msg, r[1].getErrors()[0].getMessage());
System.assertEquals(0, r[1].getErrors()[0].getFields().size());
`

// NATIVE internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:2-5
// ins_false anonymous 50.0 62.0 67.0 68.0: Database.insert(rows, false) fails
// only the row whose nested Flow create was rejected; its siblings save with
// their children and leaves.
func TestNestedFlowPartialInsertFailsOnlyRejectedRow(t *testing.T) {
	machine := nestedFlowPartialVM(t)
	runNestedFlowAttribution(t, machine, nestedFlowPartialState+nestedFlowPartialMessage+`
List<Account> a = new List<Account>{new Account(Name = 'Ok1'), new Account(Name = 'Bad2'), new Account(Name = 'Ok3')};
List<Database.SaveResult> r = Database.insert(a, false);
`+nestedFlowPartialRowCheck+`
System.assertEquals('STATE0 acct=Ok1 children=(Ok1) leaves=Ok1:1,', state(r[0].getId(), 0));
System.assertEquals(null, r[1].getId());
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Bad2']);
System.assertEquals(0, [SELECT COUNT() FROM Child__c WHERE Name = 'Bad2']);
System.assertEquals('STATE2 acct=Ok3 children=(Ok3) leaves=Ok3:1,', state(r[2].getId(), 2));
`)
}

func nestedFlowPartialUpdate(t *testing.T, idExpr string) {
	machine := nestedFlowPartialVM(t)
	runNestedFlowAttribution(t, machine, nestedFlowPartialState+nestedFlowPartialMessage+nestedFlowPartialSeed()+`
List<Account> u = new List<Account>();
List<String> names = new List<String>{'Upd1', 'Bad2', 'Upd3'};
for (Integer i = 0; i < 3; i++) u.add(new Account(Id = `+idExpr+`, Name = names[i]));
List<Database.SaveResult> r = Database.update(u, false);
`+nestedFlowPartialRowCheck+`
System.assertEquals('STATE0 acct=Upd1 children=(Seed1, Upd1) leaves=Seed1:1,Upd1:1,', state(seed[0].Id, 0));
System.assertEquals('STATE1 acct=Seed2 children=(Seed2) leaves=Seed2:1,', state(seed[1].Id, 1));
System.assertEquals('STATE2 acct=Upd3 children=(Seed3, Upd3) leaves=Seed3:1,Upd3:1,', state(seed[2].Id, 2));
`)
}

// NATIVE internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:6-9
// upd_false anonymous 50.0 62.0 67.0 68.0: Database.update(rows, false) fails
// only the rejected row; it keeps its old name and child.
func TestNestedFlowPartialUpdateFailsOnlyRejectedRow(t *testing.T) {
	nestedFlowPartialUpdate(t, "seed[i].Id")
}

// NATIVE internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:14-17
// upd_15 anonymous 50.0 62.0 67.0 68.0: the same with 15-character ids.
func TestNestedFlowPartialUpdate15CharIDsFailsOnlyRejectedRow(t *testing.T) {
	nestedFlowPartialUpdate(t, "Id.valueOf(String.valueOf(seed[i].Id).substring(0, 15))")
}

// NATIVE internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:10-13
// upd_true anonymous 50.0 62.0 67.0 68.0: an update statement throws a
// catchable DmlException naming row 1 and its Id, and nothing changes.
func TestNestedFlowPartialUpdateStatementThrowsRowException(t *testing.T) {
	machine := nestedFlowPartialVM(t)
	runNestedFlowAttribution(t, machine, nestedFlowPartialState+nestedFlowPartialMessage+nestedFlowPartialSeed()+`
List<Account> u = new List<Account>{new Account(Id = seed[0].Id, Name = 'Upd1'), new Account(Id = seed[1].Id, Name = 'Bad2'), new Account(Id = seed[2].Id, Name = 'Upd3')};
try {
	update u;
	System.assert(false, 'update saved');
} catch (DmlException e) {
	System.assertEquals('Update failed. First exception on row 1 with id ' + seed[1].Id + '; first error: FIELD_CUSTOM_VALIDATION_EXCEPTION, ' + msg + ': []', e.getMessage());
	System.assertEquals(1, e.getNumDml());
	System.assertEquals(1, e.getDmlIndex(0));
}
System.assertEquals('STATE0 acct=Seed1 children=(Seed1) leaves=Seed1:1,', state(seed[0].Id, 0));
System.assertEquals('STATE1 acct=Seed2 children=(Seed2) leaves=Seed2:1,', state(seed[1].Id, 1));
System.assertEquals('STATE2 acct=Seed3 children=(Seed3) leaves=Seed3:1,', state(seed[2].Id, 2));
`)
}

// SYNTHETIC insert counterpart of upd_true (no captured ins_true row): an
// insert statement names the failing row, 1, not row 0. Message per NATIVE
// nested-flow-partial/org.tsv:10-13.
func TestNestedFlowPartialInsertStatementNamesFailingRow(t *testing.T) {
	machine := nestedFlowPartialVM(t)
	runNestedFlowAttribution(t, machine, nestedFlowPartialMessage+`
try {
	insert new List<Account>{new Account(Name = 'Ok1'), new Account(Name = 'Bad2'), new Account(Name = 'Ok3')};
	System.assert(false, 'insert saved');
} catch (DmlException e) {
	System.assertEquals('Insert failed. First exception on row 1; first error: FIELD_CUSTOM_VALIDATION_EXCEPTION, ' + msg + ': []', e.getMessage());
	System.assertEquals(1, e.getDmlIndex(0));
}
System.assertEquals(0, [SELECT COUNT() FROM Account]);
System.assertEquals(0, [SELECT COUNT() FROM Child__c]);
`)
}
