package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestProcessPartialSaveRetryRestoresSubscriberEmailCapture(t *testing.T) {
	org := testDataOrg()
	const event = "ProcessNotification__e"
	org.Objects[event] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: event, KeyPrefix: "e00", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}},
		Records:    map[storage.ID]storage.Record{},
	}
	var updates []storage.Record
	for i, id := range []storage.ID{"001000000000001", "001000000000002"} {
		row := storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("Before")}}
		org.Objects["Account"].Records[id] = row
		update := row.Clone()
		if i == 0 {
			update.Fields["Name"] = storage.StringValue("Keep")
		} else {
			update.Fields["Name"] = storage.StringValue("Reject")
		}
		updates = append(updates, update)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, step := range []struct {
		object, timing, operation, source string
	}{
		{"Account", triggerTimingBefore, "update", `
			EventBus.publish(new ProcessNotification__e());
			for (Account row : Trigger.new) {
				if (row.Name == 'Reject') row.addError('Cannot update this account');
			}
		`},
		{event, triggerTimingAfter, "insert", `
			Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
			m.setToAddresses(new String[]{'recipient@example.invalid'});
			m.setSubject('Process notification');
			m.setPlainTextBody('Body');
			System.assert(Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m}, false)[0].isSuccess());
		`},
	} {
		program, err := CompileAnonymous(step.source)
		if err != nil {
			t.Fatal(err)
		}
		if err := machine.RegisterTrigger(Trigger{Name: step.object + "Notification", Object: step.object, Timing: step.timing, Operation: step.operation, Program: program}); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := machine.updateProcessRecords(updates, &Result{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || !rows[0].Success || rows[1].Success || rows[1].StatusCode != "FIELD_CUSTOM_VALIDATION_EXCEPTION" {
		t.Fatalf("unexpected process update results: %+v", rows)
	}
	if got := len(machine.Org.Objects["EmailMessage"].Records); got != 1 {
		t.Fatalf("stored %d messages after retry, want 1", got)
	}
	if got := machine.capturedEmails; len(got) != 1 || got[0].Subject != "Process notification" {
		t.Fatalf("unexpected captured emails after retry: %+v", got)
	}
}
