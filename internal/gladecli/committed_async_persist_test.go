package gladecli

import (
	"bytes"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func rejectAsyncRecordInsert(t *testing.T, path, condition string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec("CREATE TRIGGER reject_async BEFORE INSERT ON records WHEN " + condition +
		" BEGIN SELECT RAISE(ABORT, 'injected async save failure'); END"); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestExecCommittedAsyncPersistFailureLeavesNoQueuedJob(t *testing.T) {
	root := ownedOverloadSourceProject(t, `public class PersistQueue implements Queueable, Database.Batchable<Account> {
		public List<Account> start(Database.BatchableContext c) { return new List<Account>{new Account(Name=name)}; }
		public void execute(Database.BatchableContext c, List<Account> rows) { insert rows; }
		public void finish(Database.BatchableContext c) {}
		private String name;
		public PersistQueue(String name) { this.name = name; }
		public class Timer implements Schedulable {
			private String name;
			public Timer(String name) { this.name = name; }
			public void execute(SchedulableContext c) { insert new Account(Name=name); }
		}
		public void execute(QueueableContext c) {
			if (name == 'Failed callback') System.assert(false, 'callback failed');
			insert new Account(Name=name, Description=c.getJobId());
		}
	}`, "PersistQueue", "68.0")

	enqueue := func(name string) string { return fmt.Sprintf("System.enqueueJob(new PersistQueue('%s'));", name) }
	rejected := enqueue("Rejected callback")
	failed := enqueue("Failed callback")
	const reuse = `System.schedule('Due', '0 0 0 1 1 ? 2099', new PersistQueue.Timer('Reserved'));
		System.assertEquals(1, [SELECT COUNT() FROM CronTrigger WHERE State='WAITING']);`
	const checkpoint = `Id failedJob = [SELECT Description FROM Account WHERE Name='Committed caller'].Description;
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE Id=:failedJob AND Status='Failed']);
		Id settledJob = [SELECT Description FROM Account WHERE Name='Settled callback'].Description;
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE Id=:settledJob AND Status='Completed']);`
	for _, tc := range []struct {
		name, submit, verify string
		completed            int
		rejectSubmission     bool
	}{
		{"final save", rejected + enqueue("Sibling callback"), "", 0, false},
		{"failure checkpoint", rejected + failed, "", 0, false},
		{"later save", enqueue("Settled callback") + "caller.Description = " + failed + rejected, checkpoint, 1, false},
		{"scheduled batch", "System.scheduleBatch(new PersistQueue('Rejected callback'), 'Due', 1, 1);", reuse, 0, false},
		{"due schedule", "System.schedule('Due', '0 0 0 * * ?', new PersistQueue.Timer('Rejected callback'));", reuse, 0, false},
		{"rejected submission", rejected, "", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "org.sqlite")
			requireExecFutureProbe(t, root, path, "insert new Account(Name='Existing account');")
			callerCount, rejectName := 1, "Rejected callback"
			if tc.rejectSubmission {
				callerCount, rejectName = 0, "Committed caller"
			}
			db := rejectAsyncRecordInsert(t, path, fmt.Sprintf(`NEW.object_name = 'Account' AND NEW.record_json ->> '$.fields.Name.string' = '%s'`, rejectName))

			source := "Account caller = new Account(Name='Committed caller');" + tc.submit + "insert caller;"
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), []string{"exec", "--project", root, "--db", path, source}, &stdout, &stderr)
			if tc.verify == reuse {
				if code != 0 {
					t.Fatalf("unexpected submission failure: %s", stderr.String())
				}
				if err := runSavedSchedule(t, root, path); err == nil || !strings.Contains(err.Error(), "injected async save failure") {
					t.Fatalf("expected delayed callback save failure, got %v", err)
				}
			} else if code == 0 || !bytes.Contains(stderr.Bytes(), []byte("injected async save failure")) {
				t.Fatalf("expected async save failure, got exit %d: %s", code, stderr.String())
			}
			var jobs int
			if err := db.QueryRow(`SELECT COUNT(*) FROM records WHERE object_name = 'AsyncApexJob'
				AND (? OR record_json ->> '$.fields.Status.string' IS NOT 'Failed')`, tc.rejectSubmission).Scan(&jobs); err != nil {
				t.Fatal(err)
			}
			if jobs != tc.completed {
				t.Errorf("found %d jobs outside the permitted failure state, want %d completed", jobs, tc.completed)
			}
			requireExecFutureProbe(t, root, path, fmt.Sprintf(`
				System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='Existing account']);
				System.assertEquals(%d, [SELECT COUNT() FROM Account WHERE Name='Committed caller']);
				System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name IN ('Rejected callback', 'Sibling callback', 'Failed callback')]);
				System.assertEquals(%d, [SELECT COUNT() FROM Account WHERE Name='Settled callback']);
			`, callerCount, tc.completed)+tc.verify)
		})
	}
}
