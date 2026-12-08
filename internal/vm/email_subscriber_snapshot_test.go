package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPartialSendFlowFaultRestoresImmediateSubscriberCapture(t *testing.T) {
	const api = "67.0"
	const event = "MailNotification__e"
	org := testDataOrg()
	org.Objects[event] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: event, KeyPrefix: "e00", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}},
		Records:    map[storage.ID]storage.Record{},
	}
	account := org.Objects["Account"]
	account.Definition.WorkflowRules = []storage.WorkflowRule{{
		Name: "Notify", Active: true,
		EmailAlerts: []storage.WorkflowEmailAlert{{
			Name: "AccountAlert", Recipients: []storage.WorkflowEmailRecipient{{Type: "email", Recipient: "alert@example.invalid"}},
		}},
	}}
	org.Objects["Account"] = account
	storage.EnsureStandardObject(&org, "EmailMessage")
	email := org.Objects["EmailMessage"]
	email.Definition.FlowRules = []storage.FlowRule{{
		Name: "NotifyThenFail", Active: true, APIVersion: api,
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{
			{Kind: "action", Action: storage.FlowAction{Name: "Publish", ActionType: "apex", ClassName: "NotificationPublisher"}},
			{Kind: "customError", CustomError: storage.FlowCustomError{Name: "Reject", Messages: []storage.FlowCustomErrorMessage{{Message: "Reject after publication"}}}},
		},
	}}
	org.Objects["EmailMessage"] = email
	machine := New(nil)
	machine.SetOrg(&org)
	compile := func(source string) ir.Program {
		t.Helper()
		p, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	subscriber := compile("insert new Account(Name = 'Subscriber');")
	if err := machine.RegisterTrigger(Trigger{Name: "NotifyAccount", Object: event, Timing: triggerTimingAfter, Operation: "insert", Program: subscriber}); err != nil {
		t.Fatal(err)
	}
	publish := compile("EventBus.publish(new MailNotification__e()); System.assertEquals(2, [SELECT COUNT() FROM Account]);")
	if err := machine.RegisterClass(Class{
		Name: "NotificationPublisher", APIVersion: api,
		Methods: map[string]Method{"publish": {
			Name: "NotificationPublisher.publish", ClassName: "NotificationPublisher", ReturnType: "void",
			IsStatic: true, Access: "public", Modifiers: []string{"InvocableMethod"},
			APIVersion: api, SourceContextBound: true, Program: publish,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(compile(`
		insert new Account(Name = 'Before');
		Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
		m.setToAddresses(new String[]{'recipient@example.invalid'});
		m.setSubject('Send');
		m.setPlainTextBody('Body');
		Messaging.SendEmailResult row = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m}, false)[0];
		System.assertEquals(false, row.isSuccess());
		System.assert(row.getErrors()[0].getMessage().contains('Reject after publication'), row.getErrors()[0].getMessage());
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Subscriber']);
		System.assertEquals(0, [SELECT COUNT() FROM EmailMessage]);
	`))
	if err != nil {
		t.Fatal(err)
	}
	if got := result.CapturedEmails; len(got) != 1 {
		t.Fatalf("captured %d workflow emails after rollback, want only the earlier Account alert", len(got))
	}
	if _, account, ok := storage.LookupRecordByID(org.Objects["Account"].Records, storage.ID(result.CapturedEmails[0].WhatID)); !ok || account.Fields["Name"].String != "Before" {
		t.Fatal("surviving capture is missing its original Account")
	}
}
