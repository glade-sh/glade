package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Synthetic cases for the ordered write log of after-save Flow self-updates.
// The trigger counts follow NATIVE flow_after_save_self_update_triggers/org.tsv
// (one update-trigger pass per Update Records element of the batch) and the
// partial-save shape follows NATIVE flow_partial_rows/org.tsv: the failed row
// fails, its siblings are retried and saved. Save order of successive writes
// follows the Apex order of execution: each element's write runs its own
// before and after update triggers before the next element writes.

const flowWriteLogOtherOwner storage.ID = "005000000000077"

// flowWriteLogVM registers one after-save update Flow on Accounts whose
// Description is 'go'. Each element of steps is one Update Records element
// writing the triggering record.
func flowWriteLogVM(t *testing.T, steps [][]storage.WorkflowFieldUpdate, triggers ...selfUpdateReplayTrigger) *VM {
	t.Helper()
	org := testDataOrg()
	object := org.Objects["Account"]
	object.Definition.Fields["Rating"] = storage.Field{APIName: "Rating", Type: storage.FieldString}
	object.Definition.Fields["Description"] = storage.Field{APIName: "Description", Type: storage.FieldString}
	object.Definition.Fields["OwnerId"] = storage.Field{APIName: "OwnerId", Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User", "Group"}, RelationshipName: "Owner"}
	flowSteps := make([]storage.FlowStep, 0, len(steps))
	for i, assignments := range steps {
		flowSteps = append(flowSteps, storage.FlowStep{Kind: "recordUpdate", RecordUpdate: storage.FlowRecordUpdate{
			Name: "Write" + string(rune('A'+i)), ObjectName: "Account",
			Criteria:         []storage.WorkflowCriteriaItem{{Field: "Id", Operation: "equals", SourceField: "$Record.Id"}},
			InputAssignments: assignments,
		}})
	}
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "SuccessiveWrites", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update",
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Description", Operation: "equals", Value: "go"}},
		Steps:    flowSteps,
	}}
	org.Objects["Account"] = object
	users := org.Objects["User"]
	if users.Records == nil {
		users.SetRecords(make(map[storage.ID]storage.Record))
	}
	putFlowWriteLogRunningUser(&users)
	users.PutRecord(flowWriteLogOtherOwner, storage.Record{ID: flowWriteLogOtherOwner, Object: "User", Fields: map[string]storage.Value{
		"IsActive": storage.BooleanValue(true), "UserType": storage.StringValue("Standard"), "LastName": storage.StringValue("Other"),
	}})
	org.Objects["User"] = users
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	for i, trigger := range triggers {
		program, err := CompileAnonymous(trigger.body)
		if err != nil {
			t.Fatal(err)
		}
		name := "WriteLog" + string(rune('A'+i))
		if err := machine.RegisterTrigger(Trigger{Name: name, Object: "Account", Timing: trigger.timing, Operation: "update", Program: program}); err != nil {
			t.Fatal(err)
		}
	}
	return machine
}

// putFlowWriteLogRunningUser stores the running user under its default Id.
// Without it the lowest User Id runs the test and owns its inserts, so an
// owner write to that user would change nothing.
func putFlowWriteLogRunningUser(users *storage.ObjectState) {
	users.PutRecord(storage.DefaultUserID, storage.Record{ID: storage.DefaultUserID, Object: "User", Fields: map[string]storage.Value{
		"IsActive": storage.BooleanValue(true), "UserType": storage.StringValue("Standard"), "LastName": storage.StringValue("Running"),
	}})
}

func literal(field, value string) storage.WorkflowFieldUpdate {
	return storage.WorkflowFieldUpdate{Field: field, LiteralValue: value}
}

// Finding r3-1: a rejected interview that wrote B then C is unwound whole
// before the survivors' after-update triggers run, so they cannot query C.
func TestFlowWriteLogRejectedOriginUnwindsSuccessiveWrites(t *testing.T) {
	machine := flowWriteLogVM(t, [][]storage.WorkflowFieldUpdate{{literal("Rating", "B")}, {literal("Rating", "C")}},
		selfUpdateReplayTrigger{triggerTimingBefore, `
for (Account a : Trigger.new) {
	if (a.Name == 'Bad' && a.Rating == 'B') {
		a.addError('synthetic rejection');
	}
}
`},
		selfUpdateReplayTrigger{triggerTimingAfter, `
Integer seen = [SELECT count() FROM Account WHERE Name = 'Bad' AND Rating != null];
if (seen > 0) {
	for (Account a : Trigger.new) {
		a.addError('survivor saw ' + seen + ' rejected writes');
	}
}
`})
	runNestedFlowAttribution(t, machine, `
Account good = new Account(Name = 'Good');
Account bad = new Account(Name = 'Bad');
insert new List<Account>{good, bad};
good.Description = 'go';
bad.Description = 'go';
List<Database.SaveResult> results = Database.update(new List<Account>{good, bad}, false);
System.assert(results[0].isSuccess(), results[0].getErrors());
System.assert(!results[1].isSuccess(), 'rejected row saved');
System.assert(results[1].getErrors()[0].getMessage().contains('synthetic rejection'), results[1].getErrors()[0].getMessage());
System.assertEquals('C', [SELECT Rating FROM Account WHERE Id = :good.Id].Rating);
Account stored = [SELECT Rating, Description FROM Account WHERE Id = :bad.Id];
System.assertEquals(null, stored.Rating);
System.assertEquals(null, stored.Description);
`)
}

// Finding r3-6: element one writes B, a before trigger turns it into D, then
// element two writes C. Each element's write and trigger edits apply in save
// order, so C is stored and element two's Trigger.old holds D.
func TestFlowWriteLogTriggerEditBetweenSuccessiveWrites(t *testing.T) {
	machine := flowWriteLogVM(t, [][]storage.WorkflowFieldUpdate{{literal("Rating", "B")}, {literal("Rating", "C")}},
		selfUpdateReplayTrigger{triggerTimingBefore, `
for (Account a : Trigger.new) {
	if (a.Rating == 'B') {
		a.Rating = 'D';
	} else if (a.Rating == 'C' && Trigger.oldMap.get(a.Id).Rating != 'D') {
		a.addError('second write saw old ' + Trigger.oldMap.get(a.Id).Rating);
	}
}
`})
	runNestedFlowAttribution(t, machine, `
Account a = new Account(Name = 'Edited');
insert a;
a.Description = 'go';
update a;
System.assertEquals('C', [SELECT Rating FROM Account WHERE Id = :a.Id].Rating);
`)
}

// Finding r3-5: a Flow's OwnerId write of a rejected interview is unwound
// before the survivors' after-update triggers run.
func TestFlowWriteLogRejectedOriginUnwindsOwner(t *testing.T) {
	machine := flowWriteLogVM(t, [][]storage.WorkflowFieldUpdate{{literal("OwnerId", string(flowWriteLogOtherOwner)), literal("Rating", "B")}},
		selfUpdateReplayTrigger{triggerTimingBefore, `
for (Account a : Trigger.new) {
	if (a.Name == 'Bad' && a.Rating == 'B') {
		a.addError('synthetic rejection');
	}
}
`},
		selfUpdateReplayTrigger{triggerTimingAfter, `
Integer seen = [SELECT count() FROM Account WHERE Name = 'Bad' AND OwnerId = '` + string(flowWriteLogOtherOwner) + `'];
if (seen > 0) {
	for (Account a : Trigger.new) {
		a.addError('survivor saw the rejected owner');
	}
}
`})
	runNestedFlowAttribution(t, machine, `
Account good = new Account(Name = 'Good');
Account bad = new Account(Name = 'Bad');
insert new List<Account>{good, bad};
Id original = [SELECT OwnerId FROM Account WHERE Id = :bad.Id].OwnerId;
good.Description = 'go';
bad.Description = 'go';
List<Database.SaveResult> results = Database.update(new List<Account>{good, bad}, false);
System.assert(results[0].isSuccess(), results[0].getErrors());
System.assert(!results[1].isSuccess(), 'rejected row saved');
System.assertEquals('`+string(flowWriteLogOtherOwner)+`', String.valueOf([SELECT OwnerId FROM Account WHERE Id = :good.Id].OwnerId).left(15));
System.assertEquals(original, [SELECT OwnerId FROM Account WHERE Id = :bad.Id].OwnerId);
`)
}

// Finding r3-5: a before trigger that restores the owner a Flow changed keeps
// that assignment.
func TestFlowWriteLogTriggerRestoresOwner(t *testing.T) {
	machine := flowWriteLogVM(t, [][]storage.WorkflowFieldUpdate{{literal("OwnerId", string(flowWriteLogOtherOwner))}},
		selfUpdateReplayTrigger{triggerTimingBefore, `
for (Account a : Trigger.new) {
	a.OwnerId = Trigger.oldMap.get(a.Id).OwnerId;
}
`})
	runNestedFlowAttribution(t, machine, `
Account a = new Account(Name = 'Restored');
insert a;
Id original = [SELECT OwnerId FROM Account WHERE Id = :a.Id].OwnerId;
a.Description = 'go';
update a;
System.assertEquals(original, [SELECT OwnerId FROM Account WHERE Id = :a.Id].OwnerId);
`)
	for _, record := range machine.Org.Objects["Account"].Records {
		if record.Fields["Name"].String == "Restored" && storage.IDsEqual(record.System.OwnerID, flowWriteLogOtherOwner) {
			t.Fatalf("stored owner kept the Flow's write: %s", record.System.OwnerID)
		}
	}
}

// An exception in a nested update trigger fails every row of the owning
// partial save with CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, rolls it back and
// retries nothing, as a Flow-created child's trigger exception does in
// NATIVE all rows fail, nothing commits
// internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:18-21
// anonymous 50.0 62.0 67.0 68.0 (exc_upd_false).
func TestFlowWriteLogNestedTriggerExceptionFailsWholeSave(t *testing.T) {
	for _, timing := range []string{triggerTimingBefore, triggerTimingAfter} {
		t.Run(timing, func(t *testing.T) {
			machine := flowWriteLogVM(t, [][]storage.WorkflowFieldUpdate{{literal("Rating", "B")}},
				selfUpdateReplayTrigger{timing, `
for (Account a : Trigger.new) {
	if (a.Name == 'Boom' && a.Rating == 'B') {
		throw new IllegalArgumentException('synthetic boom');
	}
}
`})
			runNestedFlowAttribution(t, machine, `
Account plain = new Account(Name = 'Plain');
Account boom = new Account(Name = 'Boom');
insert new List<Account>{plain, boom};
plain.Description = 'plain';
boom.Description = 'go';
List<Database.SaveResult> results = Database.update(new List<Account>{plain, boom}, false);
for (Database.SaveResult result : results) {
	System.assert(!result.isSuccess(), 'row saved');
	Database.Error e = result.getErrors()[0];
	System.assertEquals(StatusCode.CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, e.getStatusCode());
	System.assert(e.getMessage().contains('synthetic boom'), e.getMessage());
	System.assertEquals(0, e.getFields().size(), e.getFields());
}
System.assertEquals(null, [SELECT Description FROM Account WHERE Id = :plain.Id].Description);
Account stored = [SELECT Rating, Description FROM Account WHERE Id = :boom.Id];
System.assertEquals(null, stored.Rating);
System.assertEquals(null, stored.Description);
`)
		})
	}
}

// Finding r3-2: failure and result keys match on the Id identity, so a
// 15-character key attributes an 18-character saved row and the reverse.
func TestProcessFailureDMLResultsMatchesIDWidths(t *testing.T) {
	const short storage.ID = "001000000000002"
	const long storage.ID = "001000000000002AAA"
	for _, tc := range []struct {
		name         string
		saved, keyed storage.ID
	}{{"short key", long, short}, {"long key", short, long}} {
		t.Run(tc.name, func(t *testing.T) {
			saved := []dml.Result{{Success: true, ID: "001000000000001AAA"}, {Success: true, ID: tc.saved}}
			records := []storage.Record{{ID: "001000000000001AAA"}, {ID: tc.saved}}
			failure := &dml.ProcessFailure{
				Result:     dml.Result{Error: "generic"},
				Failed:     map[storage.ID]bool{tc.keyed: true},
				RowResults: map[storage.ID]dml.Result{tc.keyed: {Error: "specific"}},
			}
			got, ok := processFailureDMLResults("update", saved, records, failure)
			if !ok || !got[0].Success || got[1].Success || got[1].Error != "specific" {
				t.Fatalf("row not attributed across Id widths: %+v ok=%v", got, ok)
			}
		})
	}
}

// Round 4: three successive writes A->B->C->D, each followed by a before
// trigger edit of another field. The third element's trigger rejects the
// row, so its whole log (every element's write and that element's trigger
// edit) is unwound newest first before the survivors' after-update triggers
// of that element run. The survivor keeps every write and trigger edit in
// save order.
func TestFlowWriteLogUnwindsTriggerEditsOfEveryElement(t *testing.T) {
	machine := flowWriteLogVM(t, [][]storage.WorkflowFieldUpdate{{literal("Rating", "B")}, {literal("Rating", "C")}, {literal("Rating", "D")}},
		selfUpdateReplayTrigger{triggerTimingBefore, `
for (Account a : Trigger.new) {
	String prior = Trigger.oldMap.get(a.Id).Industry;
	if (a.Rating == 'B') {
		a.Industry = 'edit-B';
	} else if (a.Rating == 'C') {
		a.Industry = prior + '+C';
	} else if (a.Rating == 'D') {
		if (a.Name == 'Bad') {
			a.addError('synthetic rejection at D');
		} else {
			a.Industry = prior + '+D';
		}
	}
}
`},
		selfUpdateReplayTrigger{triggerTimingAfter, `
for (Account a : Trigger.new) {
	if (a.Rating == 'D') {
		Integer seen = [SELECT count() FROM Account WHERE Name = 'Bad' AND (Rating != null OR Industry != null)];
		if (seen > 0) {
			a.addError('survivor saw ' + seen + ' rejected writes');
		}
	}
}
`})
	machine.Org.Objects["Account"].Definition.Fields["Industry"] = storage.Field{APIName: "Industry", Type: storage.FieldString}
	runNestedFlowAttribution(t, machine, `
Account good = new Account(Name = 'Good');
Account bad = new Account(Name = 'Bad');
insert new List<Account>{good, bad};
good.Description = 'go';
bad.Description = 'go';
List<Database.SaveResult> results = Database.update(new List<Account>{good, bad}, false);
System.assert(results[0].isSuccess(), results[0].getErrors());
System.assert(!results[1].isSuccess(), 'rejected row saved');
System.assert(results[1].getErrors()[0].getMessage().contains('synthetic rejection at D'), results[1].getErrors()[0].getMessage());
Account kept = [SELECT Rating, Industry FROM Account WHERE Id = :good.Id];
System.assertEquals('D', kept.Rating);
System.assertEquals('edit-B+C+D', kept.Industry);
Account stored = [SELECT Rating, Industry, Description FROM Account WHERE Id = :bad.Id];
System.assertEquals(null, stored.Rating);
System.assertEquals(null, stored.Industry);
System.assertEquals(null, stored.Description);
`)
}

// Round 4: the log is keyed by Id identity, so an origin given in either
// width unwinds the writes logged under the other.
func TestFlowWriteLogUnwindOriginsMatchesIDWidths(t *testing.T) {
	const long storage.ID = "001000000000042AAA"
	for _, given := range []storage.ID{long, storage.IDIdentityKey(long)} {
		t.Run(string(given), func(t *testing.T) {
			machine := flowWriteLogVM(t, nil)
			before := storage.Record{ID: long, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Keyed")}}
			after := before.Clone()
			after.Fields["Rating"] = storage.StringValue("C")
			accounts := machine.Org.Objects["Account"]
			accounts.PutRecord(long, after.Clone())
			machine.Org.Objects["Account"] = accounts
			log := machine.newFlowWriteLog()
			log.applied[storage.IDIdentityKey(long)] = []flowWrite{{object: "Account", id: long, keys: []string{"Rating"}, before: before, after: after}}
			log.unwindOrigins(map[storage.ID]bool{given: true})
			_, stored, ok := log.lookup("Account", long)
			if !ok {
				t.Fatal("record missing")
			}
			if value, has := stored.Fields["Rating"]; has && value.String != "" {
				t.Fatalf("write not unwound: %+v", value)
			}
			if len(log.applied) != 0 {
				t.Fatalf("log not cleared: %v", log.applied)
			}
		})
	}
}
