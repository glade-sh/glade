package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPartialInsertRejectedRetryDoesNotPublishID(t *testing.T) {
	const api = "67.0"
	trigger, err := CompileAnonymousWithOptions(`
if (Trigger.size == 1) {
    Trigger.new[0].addError('reject survivor on retry');
}
`, CompileOptions{APIVersion: api, Trigger: true})
	if err != nil {
		t.Fatal(err)
	}
	org := testDataOrg()
	org.APIVersion = api
	org.Objects["Account"].Definition.Fields["Name"] = storage.Field{APIName: "Name", Type: storage.FieldString, Required: true}
	machine := New(nil)
	machine.SetOrg(&org)
	if err := machine.RegisterTrigger(Trigger{Name: "RejectPartialInsertRetry", Object: "Account", Timing: triggerTimingBefore, Operation: "insert", APIVersion: api, Program: trigger}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymousWithOptions(`
Account survivor = new Account(Name = 'Survivor');
List<Account> rows = new List<Account>{survivor, new Account()};
List<Database.SaveResult> results = Database.insert(rows, false);
System.assertEquals(false, results[0].isSuccess());
System.assertEquals('reject survivor on retry', results[0].getErrors()[0].getMessage());
System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, results[1].getErrors()[0].getStatusCode());
System.assertEquals(0, [SELECT COUNT() FROM Account]);
System.assertEquals(null, survivor.Id);
System.assertEquals(null, rows[0].Id);
`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
