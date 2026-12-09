package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func pendingQueueableCount(machine *VM, className string) int {
	count := 0
	for _, job := range *machine.pendingAsyncQueue() {
		if job.Kind == "Queueable" && strings.EqualFold(job.Object.Type, className) {
			count++
		}
	}
	return count
}

func TestSavepointRollbackReleasesQueueableDuplicateSignature(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
		AsyncOptions options = new AsyncOptions();
		options.setDuplicateSignature(QueueableDuplicateSignature.builder().addString('retry').build());
		Savepoint sp = Database.setSavepoint();
		System.enqueueJob(new RetryWorker(), options);
		Database.rollback(sp);
		System.enqueueJob(new RetryWorker(), options);
	`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"anonymous", "istest"} {
		t.Run(route, func(t *testing.T) {
			org := testDataOrg()
			machine := New(nil)
			machine.SetOrg(&org)
			registerQueueableWorkerForMethodTest(t, machine, "RetryWorker", "insert new Account(Name = 'Retry worker');")
			var result Result
			if route == "istest" {
				machine.EnableTestContext()
				result, err = machine.ExecuteTestInClass(program, "SavepointRetryTest")
			} else {
				result, err = machine.Execute(program)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := pendingQueueableCount(machine, "RetryWorker"); got != 1 {
				t.Fatalf("pending RetryWorker jobs = %d, want only the retry", got)
			}
			if err := machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			if count := countRecordsByName(t, *machine.Org, "Account", "Retry worker"); count != 1 {
				t.Errorf("Accounts inserted by workers = %d, want 1 from the retry", count)
			}
		})
	}
}

func TestAtomicSendEmailRollbackRestoresAbortedQueueable(t *testing.T) {
	const api = "67.0"
	org := testDataOrg()
	storage.EnsureStandardObject(&org, "EmailMessage")
	storage.EnsureStandardObject(&org, "EmailMessageRelation")
	email := org.Objects["EmailMessage"]
	email.Definition.FlowRules = []storage.FlowRule{{
		Name: "EmailAbort", Active: true, APIVersion: api,
		TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "action", Action: storage.FlowAction{
			Name: "Abort", ActionType: "apex", ClassName: "EmailAbortAction",
			Inputs: []storage.WorkflowFieldUpdate{{Name: "messages", SourceField: "$Record"}},
		}}},
	}}
	org.Objects["EmailMessage"] = email
	abort, err := CompileAnonymousWithOptions(`
		for (AsyncApexJob job : [SELECT Id FROM AsyncApexJob WHERE Status = 'Queued']) {
			System.abortJob(job.Id);
		}
	`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	domainLabel := strings.Repeat("a", 61)
	address := "recipient@" + strings.Join([]string{domainLabel, domainLabel, domainLabel, domainLabel}, ".")
	send, err := CompileAnonymousWithOptions(`
		Id jobId = System.enqueueJob(new EarlierWorker());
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
		System.assertEquals('Queued', [SELECT Status FROM AsyncApexJob WHERE Id = :jobId].Status);
	`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	registerQueueableWorkerForMethodTest(t, machine, "EarlierWorker", "insert new Account(Name = 'Earlier worker');")
	if err := machine.RegisterClass(Class{
		Name: "EmailAbortAction", APIVersion: api,
		Methods: map[string]Method{"abort": {
			Name: "EmailAbortAction.abort", ClassName: "EmailAbortAction", ReturnType: "void",
			IsStatic: true, Access: "public", Modifiers: []string{"InvocableMethod"},
			Params:     []Param{{Name: "messages", Type: "List<EmailMessage>"}},
			APIVersion: api, SourceContextBound: true, Program: abort,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	machine.EnableTestContext()
	result, err := machine.ExecuteTestInClass(send, "AtomicAbortTest")
	if err != nil {
		t.Fatal(err)
	}
	if got := pendingQueueableCount(machine, "EarlierWorker"); got != 1 {
		t.Fatalf("pending EarlierWorker jobs after rollback = %d, want 1", got)
	}
	if err := machine.DrainAsync(&result); err != nil {
		t.Fatal(err)
	}
	if count := countRecordsByName(t, *machine.Org, "Account", "Earlier worker"); count != 1 {
		t.Errorf("Accounts inserted by the earlier worker = %d, want 1", count)
	}
}

func TestFaultedEventFlowDiscardsSubmittedQueueable(t *testing.T) {
	const api = "67.0"
	for _, route := range []string{"anonymous", "deliver"} {
		t.Run(route, func(t *testing.T) {
			machine := platformEventFlowMachine(t, loadPlatformEventFlowFixture(t), false)
			if route == "anonymous" {
				machine.testContext = nil
			}
			registerQueueableWorkerForMethodTest(t, machine, "EventWorker", "insert new Account(Name = 'Event worker');")
			program, err := CompileAnonymousWithOptions(`
				System.enqueueJob(new EventWorker());
				throw new IllegalArgumentException('subscriber fault');
			`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterClass(Class{Name: "EventFaultAction", APIVersion: api, Methods: map[string]Method{"capture": {
				Name: "EventFaultAction.capture", ClassName: "EventFaultAction", ReturnType: "void", IsStatic: true, Access: "public",
				Modifiers: []string{"InvocableMethod"}, Params: []Param{{Name: "signals", Type: "List<OwnedSignal__e>"}},
				APIVersion: api, SourceContextBound: true, Program: program,
			}}}); err != nil {
				t.Fatal(err)
			}
			event := machine.Org.Objects["OwnedSignal__e"]
			rule := platformEventFlowRule()
			rule.Steps[0].Action.ClassName = "EventFaultAction"
			rule.Steps[0].Action.ActionName = "EventFaultAction"
			event.Definition.FlowRules = []storage.FlowRule{rule}
			machine.Org.Objects["OwnedSignal__e"] = event
			records := []storage.Record{{Object: "OwnedSignal__e", Fields: map[string]storage.Value{"Token__c": storage.StringValue("unit")}}}
			result := Result{}
			if route == "anonymous" {
				err = machine.deliverPlatformEventSubscribers(records, &result, false)
			} else {
				machine.testContext.PlatformEvents = records
				err = machine.drainTestPlatformEventsFrom(&result, 0, false)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := pendingQueueableCount(machine, "EventWorker"); got != 0 {
				t.Fatalf("pending EventWorker jobs after the fault = %d, want 0", got)
			}
			if err := machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			if count := countRecordsByName(t, *machine.Org, "Account", "Event worker"); count != 0 {
				t.Errorf("Accounts inserted by the rolled-back worker = %d, want 0", count)
			}
		})
	}
}
