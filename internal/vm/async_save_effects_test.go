package vm

import (
	"errors"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// An immediate browser receipt is external. A deferred receipt and captured
// email belong to the rejected callback. None of the Apex can be replayed.
func TestRejectedCallbackEffects(t *testing.T) {
	machine := committedBatchSharingMachine(t, 1)
	configureAsyncPublisherEvents(machine)
	var received []string
	machine.ObserveLocalPlatformEvents(func(record storage.Record) {
		received = append(received, record.Fields["Token__c"].String)
	})
	registerQueueableWorkerForMethodTest(t, machine, "Sender", rollbackTestEmail("worker")+`
		EventBus.publish(new ImmediateSignal__e(Token__c='immediate'));
		EventBus.publish(new CommittedSignal__e(Token__c='after'));
		insert new Account(Name='Rejected');
	`)
	submit, err := CompileAnonymous(`System.enqueueJob(new Sender());`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(submit); err != nil {
		t.Fatal(err)
	}
	durable := machine.Org.CloneRuntimeFrozenDefinition()
	failure := errors.New("rejected callback")
	err = machine.DrainAndPersistAsync(func() error {
		if countRecordsByName(t, *machine.Org, "Account", "Rejected") != 0 {
			machine.Org.Replace(durable.CloneRuntimeFrozenDefinition())
			return failure
		}
		durable = machine.Org.CloneRuntimeFrozenDefinition()
		return nil
	})
	if !errors.Is(err, failure) {
		t.Errorf("drain error = %v, want the rejected save", err)
	}
	machine.DeliverCommittedLocalPlatformEvents()
	if !slices.Equal(received, []string{"immediate"}) {
		t.Errorf("event receipts = %v, want one immediate receipt", received)
	}
	if len(machine.capturedEmails) != 0 || len(durable.Objects["EmailMessage"].Records) != 0 {
		t.Error("rejected callback kept email")
	}
	if countRecordsByName(t, durable, "Account", "immediate") != 1 || countRecordsByName(t, durable, "Account", "after") != 0 {
		t.Error("only the independent Flow should have committed")
	}
}
