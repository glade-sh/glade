package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// nestedFlowAttributionVM: an after-save Flow of a "Start" Account updates the
// "Target" Account; the Target's own after-save Flow then writes its record,
// and an after-update trigger rejects that write. Synthetic: no native row
// covers a nested Flow's rejection in a partial save. The partial-save shape
// (failed row fails, siblings succeed) follows NATIVE flow_partial_rows/org.tsv
// and flow_followups_refire_subset_rejection/org.tsv.
func nestedFlowAttributionVM(t *testing.T, startTrigger string) *VM {
	t.Helper()
	org := testDataOrg()
	object := org.Objects["Account"]
	object.Definition.Fields["Description"] = storage.Field{APIName: "Description", Type: storage.FieldString}
	named := func(name string) []storage.WorkflowCriteriaItem {
		return []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: name}}
	}
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "ChangeTarget", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: startTrigger, Criteria: named("Start"),
		Steps: []storage.FlowStep{{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{
			Name: "UpdateTarget", ObjectName: "Account", Criteria: named("Target"),
			InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "Updated"}},
		}}},
	}, {
		Name: "TouchSelf", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update", Criteria: named("Updated"),
		Steps: []storage.FlowStep{{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{
			Name: "TouchRecord", ObjectName: "Account", Criteria: []storage.WorkflowCriteriaItem{{Field: "Id", Operation: "equals", SourceField: "$Record.Id"}},
			InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Description", LiteralValue: "touched"}},
		}}},
	}}
	org.Objects["Account"] = object
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	trigger, err := CompileAnonymous(`
for (Account a : Trigger.new) {
	if (a.Description == 'touched') {
		a.addError('nested rejection');
	}
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "RejectTouched", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: trigger}); err != nil {
		t.Fatal(err)
	}
	return machine
}

func runNestedFlowAttribution(t *testing.T, machine *VM, source string) {
	t.Helper()
	program, err := CompileAnonymous(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// The nested Flow's rejection fails the outer interview's source row and the
// partial save keeps its sibling, instead of aborting the whole save.
func TestNestedFlowRejectionFailsOriginatingRowInPartialInsert(t *testing.T) {
	machine := nestedFlowAttributionVM(t, "Create")
	runNestedFlowAttribution(t, machine, `
insert new Account(Name = 'Target');
List<Database.SaveResult> results = Database.insert(new List<Account>{new Account(Name = 'Plain'), new Account(Name = 'Start')}, false);
System.assertEquals(2, results.size());
System.assert(results[0].isSuccess(), results[0].getErrors());
System.assert(!results[1].isSuccess(), 'originating row saved');
System.assertEquals(null, results[1].getId());
System.assert(results[1].getErrors()[0].getMessage().contains('nested rejection'), results[1].getErrors()[0].getMessage());
System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Plain']);
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Start']);
Account target = [SELECT Name, Description FROM Account WHERE Name IN ('Target', 'Updated')];
System.assertEquals('Target', target.Name);
System.assertEquals(null, target.Description);
`)
}

// The rejected record is itself in the save, but its own interview did not
// fail: the originating row fails, the Target row is retried and saved.
func TestNestedFlowRejectionDoesNotBlameMatchingSavedRow(t *testing.T) {
	machine := nestedFlowAttributionVM(t, "Update")
	runNestedFlowAttribution(t, machine, `
Account target = new Account(Name = 'Target');
Account source = new Account(Name = 'Idle');
insert new List<Account>{target, source};
target.Description = 'outer';
source.Name = 'Start';
List<Database.SaveResult> results = Database.update(new List<Account>{target, source}, false);
System.assert(results[0].isSuccess(), results[0].getErrors());
System.assertEquals(target.Id, results[0].getId());
System.assert(!results[1].isSuccess(), 'originating row saved');
System.assertEquals(source.Id, results[1].getId());
System.assert(results[1].getErrors()[0].getMessage().contains('nested rejection'), results[1].getErrors()[0].getMessage());
Account storedTarget = [SELECT Name, Description FROM Account WHERE Id = :target.Id];
System.assertEquals('Target', storedTarget.Name);
System.assertEquals('outer', storedTarget.Description);
System.assertEquals('Idle', [SELECT Name FROM Account WHERE Id = :source.Id].Name);
`)
}
