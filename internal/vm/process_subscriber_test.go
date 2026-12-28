package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE process_committed_markers/org.tsv:18-25,34-41,50-57.
// This invokes just the process target element. Its source owns any later retry.
func TestProcessPartialSaveSubscriberWrites(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mixed, fail bool
		want        int
	}{
		{"refused", false, false, 1}, {"mixed", true, false, 2}, {"subscriberFailure", false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			end := ` insert new Account(Name='observer'); System.enqueueJob(new ReceiptJob());`
			if tc.fail {
				end += ` System.assert(false,'subscriber failure');`
			}
			machine := newEmailRollbackTestVM(t, end)
			machine.Org.Objects["Account"] = testDataOrg().Objects["Account"]
			registerQueueableWorkerForMethodTest(t, machine, "ReceiptJob", `insert new Account(Name='worker');`)
			updates := make([]storage.Record, 2)
			for i, id := range []storage.ID{"001000000000001", "001000000000002"} {
				row := storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("before")}}
				machine.Org.Objects["Account"].Records[id] = row
				updates[i] = row.Clone()
				updates[i].Fields["Name"] = storage.StringValue([]string{"reject", "keep"}[i])
			}
			if !tc.mixed {
				updates = updates[:1]
			}
			program, err := CompileAnonymous(`EventBus.publish(new IndependentSend__e());
				for (Account a : Trigger.new) if (a.Name=='reject') a.addError('target refused');`)
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "PublishSignal", Object: "Account", Timing: triggerTimingBefore, Operation: "update", Program: program}); err != nil {
				t.Fatal(err)
			}
			rows, err := machine.updateProcessRecords(updates, &Result{})
			if !tc.fail && (err != nil || len(rows) != len(updates) || rows[0].Success || tc.mixed && !rows[1].Success) {
				t.Fatalf("target results %v, err %v", rows, err)
			}
			if tc.fail && err == nil && (len(rows) != 1 || rows[0].Success) {
				t.Fatal("subscriber exception disappeared")
			}
			if tc.mixed && machine.Org.Objects["Account"].Records[updates[1].ID].Fields["Name"].String != "keep" {
				t.Fatal("surviving target not saved")
			}
			if machine.Org.Objects["Account"].Records[updates[0].ID].Fields["Name"].String != "before" {
				t.Fatal("refused target changed")
			}
			count := 0
			for _, row := range machine.Org.Objects["Account"].Records {
				if row.Fields["Name"].String == "observer" {
					count++
				}
			}
			if count != tc.want || len(machine.localAsyncJobs) != tc.want {
				t.Errorf("stored observers %d, jobs %d, want %d", count, len(machine.localAsyncJobs), tc.want)
			}
			if got := len(machine.capturedEmails); got != min(1, tc.want) || len(machine.Org.Objects["EmailMessage"].Records) != got {
				t.Errorf("captured %d emails, stored %d", got, len(machine.Org.Objects["EmailMessage"].Records))
			}
		})
	}
}
