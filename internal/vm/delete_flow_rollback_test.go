package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecPartialDeleteRollsBackRejectedFlowEmail(t *testing.T) {
	const api = "67.0"
	org := testDataOrg()
	org.APIVersion = api
	account := org.Objects["Account"]
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "RejectDelete", APIVersion: api, Active: true,
		TriggerType: "RecordBeforeDelete", RecordTriggerType: "Delete",
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "Blocked"}},
		Steps: []storage.FlowStep{
			{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{
				Name: "CreateMarker", ObjectName: "Account",
				InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "Rollback marker"}},
			}},
			{Kind: "action", Action: storage.FlowAction{
				Name: "QueueEmail", ActionType: "apex", ClassName: "DeleteEmailAction",
				Inputs: []storage.WorkflowFieldUpdate{{Name: "records", SourceField: "$Record"}},
			}},
			{Kind: "customError", CustomError: storage.FlowCustomError{
				Name: "Reject", Messages: []storage.FlowCustomErrorMessage{{Message: "Delete rejected by Flow"}},
			}},
		},
	}}
	org.Objects["Account"] = account
	machine := New(nil)
	machine.SetOrg(&org)

	options := CompileOptions{APIVersion: api}
	action, err := CompileAnonymousWithOptions(`
Messaging.SingleEmailMessage email = new Messaging.SingleEmailMessage();
email.setToAddresses(new List<String>{'rejected@example.test'});
email.setSubject(records[0].Name);
email.setPlainTextBody('Delete notification');
Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{email});
`, options)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{Name: "DeleteEmailAction", APIVersion: api, Methods: map[string]Method{
		"queue": {
			Name: "DeleteEmailAction.queue", ClassName: "DeleteEmailAction", ReturnType: "void",
			IsStatic: true, Access: "public", Modifiers: []string{"InvocableMethod"},
			Params:     []Param{{Name: "records", Type: "List<Account>"}},
			APIVersion: api, SourceContextBound: true, Program: action,
		},
	}}); err != nil {
		t.Fatal(err)
	}

	program, err := CompileAnonymousWithOptions(`
Account blocked = new Account(Name = 'Blocked');
Account allowed = new Account(Name = 'Allowed');
insert new List<Account>{blocked, allowed};
List<Database.DeleteResult> rows = Database.delete(new List<Account>{blocked, allowed}, false);
System.assertEquals(false, rows[0].isSuccess());
System.assert(rows[0].getErrors()[0].getMessage().contains('Delete rejected by Flow'));
System.assertEquals(true, rows[1].isSuccess());
System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Id = :blocked.Id]);
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Id = :allowed.Id]);
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Rollback marker']);
`, options)
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(result.CapturedEmails); got != 0 {
		t.Errorf("captured emails after rejected delete = %d, want 0", got)
	}
}
