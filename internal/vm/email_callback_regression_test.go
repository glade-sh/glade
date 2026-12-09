package vm

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func rollbackTestEmail(subject string) string {
	const send = `
		Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
		m.setToAddresses(new String[]{'example@example.invalid'});
		m.setSubject('SUBJECT');
		m.setPlainTextBody('Body');
		System.assert(Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m}, false)[0].isSuccess());`
	return strings.ReplaceAll(send, "SUBJECT", subject)
}

func newEmailRollbackTestVM(t *testing.T, afterSend string) *VM {
	t.Helper()
	machine := New(nil)
	org := storage.NewOrgState()
	const event = "IndependentSend__e"
	org.Objects[event] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: event, KeyPrefix: "e00", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}},
		Records:    map[storage.ID]storage.Record{},
	}
	machine.SetOrg(&org)
	subscriber, err := CompileAnonymous(rollbackTestEmail("subscriber") + afterSend)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "SendIndependently", Object: event, Timing: triggerTimingAfter, Operation: "insert", Program: subscriber}); err != nil {
		t.Fatal(err)
	}
	return machine
}

func TestFailedQueueableDiscardsOwnEmailCapture(t *testing.T) {
	testQueueableEmailRollback(t, "", "EventBus.publish(new IndependentSend__e());", "", "intentional worker failure", true)
}

func TestFailedQueueablePreservesSubscriberCaptureAfterSavepointRollback(t *testing.T) {
	testQueueableEmailRollback(t, "Savepoint sp = Database.setSavepoint();", `
		EventBus.publish(new IndependentSend__e());
		Database.rollback(sp);
		Database.rollback(sp);`, "", "intentional worker failure", true)
}

// The subscriber is its own transaction: when it throws, it rolls back, and
// email sent in a rolled-back transaction is not sent (Apex Messaging
// documentation). Only a subscriber that completes keeps its email.
func TestFailedQueueableDiscardsThrowingSubscriberEmailCapture(t *testing.T) {
	testQueueableEmailRollback(t, "", "EventBus.publish(new IndependentSend__e());", "System.assert(false, 'subscriber failure');", "subscriber failure", false)
}

func testQueueableEmailRollback(t *testing.T, beforeSend, publish, afterSubscriberSend, failure string, subscriberCommits bool) {
	t.Helper()
	machine := newEmailRollbackTestVM(t, afterSubscriberSend)
	registerQueueableWorkerForMethodTest(t, machine, "EmailWorker", beforeSend+rollbackTestEmail("worker")+publish+`
		System.assert(false, 'intentional worker failure');`)
	submit, err := CompileAnonymous(rollbackTestEmail("submitter") + " System.enqueueJob(new EmailWorker());")
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(submit)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err == nil || !strings.Contains(err.Error(), failure) {
		t.Fatalf("drain error = %v", err)
	}
	want := []string{"submitter"}
	if subscriberCommits {
		want = append(want, "subscriber")
	}
	read, err := CompileAnonymous(fmt.Sprintf(`System.assertEquals(0, [SELECT COUNT() FROM EmailMessage WHERE Subject = 'worker']);
		System.assertEquals(%d, [SELECT COUNT() FROM EmailMessage WHERE Subject = 'subscriber']);
		System.assertEquals(1, [SELECT COUNT() FROM EmailMessage WHERE Subject = 'submitter']);`, len(want)-1))
	if err != nil {
		t.Fatal(err)
	}
	result, err = machine.Execute(read)
	if err != nil {
		t.Fatal(err)
	}
	var subjects []string
	for _, email := range result.CapturedEmails {
		subjects = append(subjects, email.Subject)
	}
	if !slices.Equal(subjects, want) {
		t.Fatalf("captured subjects = %q, want %q", subjects, want)
	}
}

func TestFullOrgRollbackRestoresEmailCaptures(t *testing.T) {
	machine := newEmailRollbackTestVM(t, "")
	point := machine.beginDMLRollbackPoint(true, true)
	program, err := CompileAnonymous("EventBus.publish(new IndependentSend__e());")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if len(machine.capturedEmails) != 1 || len(machine.Org.Objects["EmailMessage"].Records) != 1 {
		t.Fatal("subscriber did not send and store one email")
	}
	if err := machine.restoreDMLRollbackPoint(point); err != nil {
		t.Fatal(err)
	}
	if stored, captured := len(machine.Org.Objects["EmailMessage"].Records), len(machine.capturedEmails); stored != 0 || captured != 0 {
		t.Fatalf("after snapshot restore: %d stored, %d captured, want zero of each", stored, captured)
	}
}

func TestSendEmailCommentedRecipientCreatesOneRelation(t *testing.T) {
	machine := New(nil)
	org := storage.NewOrgState()
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(`
		String recipient = 'name@example.invalid (Last, First)';
		Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
		m.setToAddresses(new String[]{recipient});
		m.setSubject('Commented mailbox');
		m.setPlainTextBody('Body');
		System.assert(Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m}, false)[0].isSuccess());
		System.assertEquals(1, [SELECT COUNT() FROM EmailMessage]);
		List<EmailMessageRelation> relations = [SELECT RelationAddress FROM EmailMessageRelation];
		System.assertEquals(1, relations.size());
		System.assertEquals(recipient, relations[0].RelationAddress);
	`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
