package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Owner shares the Flow write log reconciles (flow_write_log.go flushOwners)
// roll back with the statement or savepoint that wrote them. A record keeps
// exactly one Owner share row, for its stored owner: NATIVE
// internal/apextest/testdata/conformance/owner_transfer_share_rows/org.tsv
// (transfer.apex reads the Owner row of a transferred record as a single
// row, and it belongs to the new owner).

const (
	ownerShareRollbackFlowOwner storage.ID = "005000000000078"
	ownerShareRollbackDMLOwner  storage.ID = "005000000000079"
)

func ownerShareRollbackVM(t *testing.T, triggers ...selfUpdateReplayTrigger) *VM {
	t.Helper()
	org := ownerShareDeleteLimitsOrg()
	object := org.Objects["LedgerItem__c"]
	object.Definition.Fields["Description__c"] = storage.Field{APIName: "Description__c", Type: storage.FieldString}
	object.Definition.Fields["OwnerId"] = storage.Field{APIName: "OwnerId", Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User", "Group"}, RelationshipName: "Owner"}
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "FlowOwner", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update",
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Description__c", Operation: "equals", Value: "go"}},
		Steps: []storage.FlowStep{{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{
			Name: "WriteOwner", ObjectName: "LedgerItem__c",
			Criteria:         []storage.WorkflowCriteriaItem{{Field: "Id", Operation: "equals", SourceField: "$Record.Id"}},
			InputAssignments: []storage.WorkflowFieldUpdate{{Field: "OwnerId", LiteralValue: string(ownerShareRollbackFlowOwner)}},
		}}},
	}}
	org.Objects["LedgerItem__c"] = object
	users := org.Objects["User"]
	if users.Records == nil {
		users.SetRecords(make(map[storage.ID]storage.Record))
	}
	for _, id := range []storage.ID{ownerShareRollbackFlowOwner, ownerShareRollbackDMLOwner} {
		users.PutRecord(id, storage.Record{ID: id, Object: "User", Fields: map[string]storage.Value{
			"IsActive": storage.BooleanValue(true), "UserType": storage.StringValue("Standard"), "LastName": storage.StringValue("Owner " + string(id)),
		}})
	}
	org.Objects["User"] = users
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	for i, trigger := range triggers {
		program, err := CompileAnonymous(trigger.body)
		if err != nil {
			t.Fatal(err)
		}
		if err := machine.RegisterTrigger(Trigger{Name: "OwnerShareRollback" + string(rune('A'+i)), Object: "LedgerItem__c", Timing: trigger.timing, Operation: "update", Program: program}); err != nil {
			t.Fatal(err)
		}
	}
	return machine
}

func TestFlowWriteLogOwnerShareRollsBack(t *testing.T) {
	const check = `
List<LedgerItem__Share> owners = [SELECT UserOrGroupId FROM LedgerItem__Share WHERE ParentId = :row.Id AND RowCause = 'Owner'];
System.assertEquals(1, owners.size(), 'Owner share rows: ' + owners);
System.assertEquals(original, owners[0].UserOrGroupId);
System.assertEquals(original, [SELECT OwnerId FROM LedgerItem__c WHERE Id = :row.Id].OwnerId);
`
	for _, test := range []struct {
		name     string
		triggers []selfUpdateReplayTrigger
		source   string
	}{
		{"savepointAfterFlowOwner", nil, `
LedgerItem__c row = new LedgerItem__c(Name = 'Row');
insert row;
Id original = [SELECT OwnerId FROM LedgerItem__c WHERE Id = :row.Id].OwnerId;
Savepoint sp = Database.setSavepoint();
row.Description__c = 'go';
update row;
System.assertEquals('` + string(ownerShareRollbackFlowOwner) + `', String.valueOf([SELECT OwnerId FROM LedgerItem__c WHERE Id = :row.Id].OwnerId).left(15));
Database.rollback(sp);
` + check},
		{"savepointAfterDMLAndFlowOwner", nil, `
LedgerItem__c row = new LedgerItem__c(Name = 'Row');
insert row;
Id original = [SELECT OwnerId FROM LedgerItem__c WHERE Id = :row.Id].OwnerId;
Savepoint sp = Database.setSavepoint();
row.Description__c = 'go';
row.OwnerId = '` + string(ownerShareRollbackDMLOwner) + `';
update row;
Database.rollback(sp);
` + check},
		{"triggerExceptionAfterFlowOwner", []selfUpdateReplayTrigger{{triggerTimingAfter, `
for (LedgerItem__c r : (List<LedgerItem__c>) Trigger.new) {
	if (String.valueOf(r.OwnerId).left(15) == '` + string(ownerShareRollbackFlowOwner) + `') {
		throw new IllegalArgumentException('synthetic failure');
	}
}
`}}, `
LedgerItem__c row = new LedgerItem__c(Name = 'Row');
insert row;
Id original = [SELECT OwnerId FROM LedgerItem__c WHERE Id = :row.Id].OwnerId;
row.Description__c = 'go';
row.OwnerId = '` + string(ownerShareRollbackDMLOwner) + `';
try {
	update row;
	System.assert(false, 'update succeeded');
} catch (DmlException e) {
}
` + check},
	} {
		t.Run(test.name, func(t *testing.T) {
			machine := ownerShareRollbackVM(t, test.triggers...)
			program, err := CompileAnonymousWithOptions(test.source, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			owners := 0
			for _, row := range machine.Org.Objects["LedgerItem__Share"].Records {
				if !row.System.IsDeleted && row.Fields["RowCause"].String == "Owner" {
					owners++
				}
			}
			if owners != 1 {
				t.Fatalf("stored Owner share rows = %d, want 1", owners)
			}
		})
	}
}
