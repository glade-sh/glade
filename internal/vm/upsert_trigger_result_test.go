package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPartialExternalIDUpsertPreservesTriggerResultOrder(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			org.APIVersion = api
			account := org.Objects["Account"]
			account.Definition.Fields["External_Key__c"] = storage.Field{
				APIName: "External_Key__c", Type: storage.FieldString, ExternalID: true, Unique: true, Length: 3,
			}
			org.Objects["Account"] = account
			machine := New(nil)
			machine.SetOrg(&org)
			for _, step := range []struct {
				name   string
				timing string
				op     string
				source string
			}{
				{"OverflowInsert", triggerTimingBefore, "insert", `
for (Account row : Trigger.new) {
	if (row.Name == 'Overflow') row.External_Key__c = 'too long';
}`},
				{"RejectUpdate", triggerTimingAfter, "update", `
for (Account row : Trigger.new) {
	if (row.Name == 'Reject') row.addError('Rejected after update');
}`},
			} {
				program, err := CompileAnonymousWithOptions(step.source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if err := machine.RegisterTrigger(Trigger{
					Name: step.name, Object: "Account", Timing: step.timing, Operation: step.op, APIVersion: api, Program: program,
				}); err != nil {
					t.Fatal(err)
				}
			}
			program, err := CompileAnonymousWithOptions(`
Account existing = new Account(Name = 'Before update', External_Key__c = 'old');
insert existing;
List<Database.UpsertResult> rows = Database.upsert(new List<Account>{
	new Account(Name = 'Overflow', External_Key__c = 'bad'),
	new Account(Name = 'Reject', External_Key__c = 'old'),
	new Account(Name = 'Keep', External_Key__c = 'new')
}, Account.Fields.External_Key__c, false);
System.assertEquals(3, rows.size());
System.assertEquals(false, rows[0].isSuccess());
System.assertEquals(false, rows[1].isSuccess());
System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(rows[0].getErrors()[0].getStatusCode()));
System.assertEquals(true, rows[0].isCreated());
System.assertEquals('FIELD_CUSTOM_VALIDATION_EXCEPTION', String.valueOf(rows[1].getErrors()[0].getStatusCode()));
System.assertEquals('Rejected after update', rows[1].getErrors()[0].getMessage());
System.assertEquals(true, rows[2].isSuccess());
System.assertEquals(true, rows[2].isCreated());
System.assertEquals('Before update', [SELECT Name FROM Account WHERE Id = :existing.Id].Name);
System.assertEquals(rows[2].getId(), [SELECT Id FROM Account WHERE External_Key__c = 'new'].Id);
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Overflow']);
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
