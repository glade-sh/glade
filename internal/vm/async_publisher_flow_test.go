package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// Native anonymous PE08B/E/G (APIs 62 and 67) distinguish the two event
// publication behaviors on rollback. Exercise both at async job boundaries.
func TestFailedAsyncPublisherRetainsImmediateEventFlow(t *testing.T) {
	const body = `
		System.assert(EventBus.publish(new ImmediateSignal__e(Token__c='immediate')).isSuccess());
		System.assert(EventBus.publish(new CommittedSignal__e(Token__c='after commit')).isSuccess());
		System.assert(false, 'publisher failed');
	`
	for _, kind := range []string{"Queueable", "BatchApex"} {
		t.Run(kind, func(t *testing.T) {
			machine := committedBatchSharingMachine(t, 1)
			configureAsyncPublisherEvents(machine)
			var submission ir.Program
			if kind == "BatchApex" {
				submission = committedBatchSharingSubmission(t, machine, 1, body)
			} else {
				registerQueueableWorkerForMethodTest(t, machine, "EventPublisher", body)
				var err error
				submission, err = CompileAnonymous("System.enqueueJob(new EventPublisher());")
				if err != nil {
					t.Fatal(err)
				}
			}
			result, err := machine.Execute(submission)
			if err != nil {
				t.Fatal(err)
			}
			err = machine.DrainCommittedAsync(&result, func() error { return nil })
			if kind == "Queueable" {
				if err == nil || !strings.Contains(err.Error(), "publisher failed") {
					t.Fatalf("expected Queueable publisher failure, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if got := countRecordsByName(t, *machine.Org, "Account", "immediate"); got != 1 {
				t.Errorf("immediate Flow deliveries = %d, want 1", got)
			}
			if got := countRecordsByName(t, *machine.Org, "Account", "after commit"); got != 0 {
				t.Errorf("after-commit Flow deliveries = %d, want 0", got)
			}
		})
	}
}

func configureAsyncPublisherEvents(machine *VM) {
	storage.EnsureStandardObject(machine.Org, "Account")
	create := storage.FlowRecordCreate{Name: "Write", ObjectName: "Account",
		InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", SourceField: "Token__c"}}}
	rule := storage.FlowRule{Name: "RecordSignal", Active: true, TriggerType: "PlatformEvent",
		Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: create}}}
	for _, event := range []struct{ name, behavior, prefix string }{
		{"ImmediateSignal__e", "PublishImmediately", "e00"},
		{"CommittedSignal__e", "PublishAfterCommit", "e01"},
	} {
		machine.Org.Objects[event.name] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: event.name, KeyPrefix: event.prefix, Metadata: map[string]string{"publishBehavior": event.behavior},
			Fields:    map[string]storage.Field{"Token__c": {APIName: "Token__c", Type: storage.FieldString, Length: 80}},
			FlowRules: []storage.FlowRule{rule},
		}, Records: map[storage.ID]storage.Record{}}
	}
}

func TestQueueableAfterCommitTriggerPublishesImmediateChild(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fault string
		want  int
	}{
		{"commit", "", 1},
		{"rollback", "System.assert(false, 'publisher failed');", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := committedBatchSharingMachine(t, 1)
			configureAsyncPublisherEvents(machine)
			parent := machine.Org.Objects["CommittedSignal__e"]
			parent.Definition.FlowRules = nil // Only the child has a Flow.
			machine.Org.Objects["CommittedSignal__e"] = parent
			trigger, err := CompileAnonymous(`for (CommittedSignal__e parent : Trigger.new) {
				System.assert(EventBus.publish(new ImmediateSignal__e(Token__c=parent.Token__c)).isSuccess());
			}`)
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "ForwardSignal", Object: "CommittedSignal__e",
				Timing: triggerTimingAfter, Operation: "insert", Program: trigger}); err != nil {
				t.Fatal(err)
			}
			registerQueueableWorkerForMethodTest(t, machine, "EventPublisher",
				`System.assert(EventBus.publish(new CommittedSignal__e(Token__c='child')).isSuccess());`+tc.fault)
			submit, err := CompileAnonymous("System.enqueueJob(new EventPublisher());")
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(submit)
			if err != nil {
				t.Fatal(err)
			}
			err = machine.DrainCommittedAsync(&result, func() error { return nil })
			if tc.fault == "" && err != nil || tc.fault != "" && (err == nil || !strings.Contains(err.Error(), "publisher failed")) {
				t.Fatalf("unexpected publisher result: %v", err)
			}
			if got := countRecordsByName(t, *machine.Org, "Account", "child"); got != tc.want {
				t.Fatalf("child Flow deliveries = %d, want %d", got, tc.want)
			}
		})
	}
}
