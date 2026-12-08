package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestAtomicSendEmailRollsBackFlowQueueable(t *testing.T) {
	const api = "67.0"
	org := testDataOrg()
	storage.EnsureStandardObject(&org, "EmailMessage")
	storage.EnsureStandardObject(&org, "EmailMessageRelation")
	email := org.Objects["EmailMessage"]
	email.Definition.FlowRules = []storage.FlowRule{{
		Name: "EmailFollowup", Active: true, APIVersion: api,
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{
			Name: "Submit", ActionType: "apex", ClassName: "EmailFollowupAction",
			Inputs: []storage.WorkflowFieldUpdate{{Name: "messages", SourceField: "$Record"}},
		}}},
	}}
	org.Objects["EmailMessage"] = email
	const signedEnqueue = `
		AsyncOptions options = new AsyncOptions();
		options.setDuplicateSignature(QueueableDuplicateSignature.builder().addString('followup').build());
		System.enqueueJob(new FollowupWorker(), options);
	`
	enqueue, err := CompileAnonymousWithOptions(signedEnqueue, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	domainLabel := strings.Repeat("a", 61)
	address := "recipient@" + strings.Join([]string{domainLabel, domainLabel, domainLabel, domainLabel}, ".")
	send, err := CompileAnonymousWithOptions(`
		Messaging.SingleEmailMessage first = new Messaging.SingleEmailMessage();
		first.setToAddresses(new String[]{'first@example.invalid'});
		first.setSubject('First');
		first.setPlainTextBody('Body');
		Messaging.SingleEmailMessage second = new Messaging.SingleEmailMessage();
		second.setToAddresses(new String[]{'`+address+`'});
		second.setSubject('Second');
		second.setPlainTextBody('Body');
		try {
			Messaging.sendEmail(new Messaging.SingleEmailMessage[]{first, second}, true);
			System.assert(false, 'expected atomic send to fail');
		} catch (EmailException e) {
			System.assert(e.getMessage().contains('row 1; first error: STRING_TOO_LONG'), e.getMessage());
		}
		System.assertEquals(1, Limits.getQueueableJobs());
		System.assertEquals(0, [SELECT COUNT() FROM AsyncApexJob]);
	`+signedEnqueue, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}

	for _, route := range []string{"anonymous", "istest"} {
		t.Run(route, func(t *testing.T) {
			fixture := org.Clone()
			machine := New(nil)
			machine.SetOrg(&fixture)
			registerQueueableWorkerForMethodTest(t, machine, "FollowupWorker", "insert new Account(Name = 'Flow followup');")
			if err := machine.RegisterClass(Class{
				Name: "EmailFollowupAction", APIVersion: api,
				Methods: map[string]Method{"submit": {
					Name: "EmailFollowupAction.submit", ClassName: "EmailFollowupAction", ReturnType: "void",
					IsStatic: true, Access: "public", Modifiers: []string{"InvocableMethod"},
					Params:     []Param{{Name: "messages", Type: "List<EmailMessage>"}},
					APIVersion: api, SourceContextBound: true, Program: enqueue,
				}},
			}); err != nil {
				t.Fatal(err)
			}
			var result Result
			if route == "istest" {
				machine.EnableTestContext()
				result, err = machine.ExecuteTestInClass(send, "AtomicSendTest")
			} else {
				result, err = machine.Execute(send)
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, object := range []string{"EmailMessage", "EmailMessageRelation"} {
				if records := len(machine.Org.Objects[object].Records); records != 0 {
					t.Errorf("%s records after rollback = %d, want 0", object, records)
				}
			}
			if got := len(*machine.pendingAsyncQueue()); got != 1 {
				t.Fatalf("pending jobs after retry = %d, want only the retry", got)
			}
			if err := machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			if count := countRecordsByName(t, *machine.Org, "Account", "Flow followup"); count != 1 {
				t.Errorf("Accounts inserted by Queueables = %d, want 1 from the retry", count)
			}
		})
	}
}
