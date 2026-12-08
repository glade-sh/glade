package gladecli

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeExecFutureProject(t *testing.T, api, worker string) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	path := filepath.Join(root, "force-app/main/default/classes/FutureWorker.cls")
	writeTestFile(t, path, "public class FutureWorker { "+worker+" }")
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	return root
}

func runExecFutureProbe(t *testing.T, root, db, source string) (int, string) {
	t.Helper()
	args := []string{"exec", "--project", root}
	if db != "" {
		args = append(args, "--db", db)
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), append(args, source), &stdout, &stderr)
	return code, stdout.String() + stderr.String()
}

func requireExecFutureProbe(t *testing.T, root, db, source string) {
	t.Helper()
	if code, out := runExecFutureProbe(t, root, db, source); code != 0 {
		t.Fatalf("exec exit %d: %s", code, out)
	}
}

func TestExecFutureSubmissionBlocksCallout(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			rows, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/callout_uncommitted_work/native",
				"api"+strings.TrimSuffix(api, ".0"), "anonymous", "org.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			_, row, found := strings.Cut(string(rows), "\nUW10\t")
			if !found {
				t.Fatal("missing native UW10 row")
			}
			want, _, _ := strings.Cut(row, "\n")
			root := writeExecFutureProject(t, api, "@future public static void later() {}")
			requireExecFutureProbe(t, root, "", `
				FutureWorker.later();
				HttpRequest request=new HttpRequest();
				request.setEndpoint('https://native.invalid');
				request.setMethod('GET');
				String observed='ok';
				try { new Http().send(request); }
				catch(Exception err) { observed=err.getTypeName()+'|'+err.getMessage(); }
				System.assertEquals('`+want+`', observed);
			`)
		})
	}
}

func TestExecFailedFutureDiscardsChildJob(t *testing.T) {
	root := writeExecFutureProject(t, "67.0", `
		public class Child implements Queueable {
			public void execute(QueueableContext context) {
				insert new Account(Name='review-child');
			}
		}
		@future public static void fail() {
			insert new Account(Name='review-rolled-back');
			System.enqueueJob(new Child());
			throw new IllegalArgumentException('review future failure');
		}
		@future public static void succeed() {
			System.enqueueJob(new Child());
		}
		@future public static void sibling() {
			insert new Account(Name='review-sibling');
		}
	`)
	db := filepath.Join(root, "org.sqlite")
	requireExecFutureProbe(t, root, db, "FutureWorker.fail(); FutureWorker.sibling();")
	requireExecFutureProbe(t, root, db, `
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name IN ('review-rolled-back', 'review-child')]);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-sibling']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Failed']);
		System.assertEquals(0, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable']);
	`)
	requireExecFutureProbe(t, root, db, "FutureWorker.succeed();")
	requireExecFutureProbe(t, root, db, `
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-child']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Completed']);
	`)
}

func TestExecFuturePersistFailureLeavesNoQueuedJob(t *testing.T) {
	root := writeExecFutureProject(t, "67.0", `
		@future public static void later() { insert new Account(Name='review-future'); }
	`)
	path := filepath.Join(root, "org.sqlite")
	requireExecFutureProbe(t, root, path, "insert new Account(Name='review-existing');")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER reject_future_record BEFORE INSERT ON records
		WHEN NEW.object_name = 'Account' AND instr(NEW.record_json, '"review-future"') > 0
		BEGIN SELECT RAISE(ABORT, 'injected future save failure'); END`); err != nil {
		t.Fatal(err)
	}
	const submit = "insert new Account(Name='review-caller'); FutureWorker.later();"
	if code, out := runExecFutureProbe(t, root, path, submit); code == 0 || !strings.Contains(out, "injected future save failure") {
		t.Fatalf("expected write failure, got exit %d: %s", code, out)
	}
	requireExecFutureProbe(t, root, path, `
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-existing']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name IN ('review-caller', 'review-future')]);
	`)
	var jobs int
	if err := db.QueryRow("SELECT COUNT(*) FROM records WHERE object_name = 'AsyncApexJob'").Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 0 {
		t.Fatalf("failed save persisted %d async job records", jobs)
	}
	if _, err := db.Exec("DROP TRIGGER reject_future_record"); err != nil {
		t.Fatal(err)
	}
	requireExecFutureProbe(t, root, path, submit)
	requireExecFutureProbe(t, root, path, `
		System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name IN ('review-caller', 'review-future')]);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
	`)
}

func TestExecFutureArgumentsCapturedAtSubmission(t *testing.T) {
	root := writeExecFutureProject(t, "67.0", `
		@future public static void later(List<String> names) {
			insert new Account(Name=names[0]);
		}
	`)
	db := filepath.Join(root, "org.sqlite")
	requireExecFutureProbe(t, root, db, `
		List<String> names = new List<String>{'review-before'};
		FutureWorker.later(names);
		names[0]='review-after';
	`)
	requireExecFutureProbe(t, root, db, `
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-before']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='review-after']);
	`)
}

func TestExecDeferredFutureBoundsImmediateQueueableChain(t *testing.T) {
	root := writeExecFutureProject(t, "67.0", `
		public class Child implements Queueable {
			private Integer remaining;
			public Child(Integer remaining) { this.remaining = remaining; }
			public void execute(QueueableContext context) {
				if (remaining > 1) System.enqueueJob(new Child(remaining - 1));
			}
		}
		@future public static void later() { System.enqueueJob(new Child(100)); }
	`)
	db := filepath.Join(root, "org.sqlite")
	code, out := runExecFutureProbe(t, root, db, "FutureWorker.later();")
	if code == 0 || !strings.Contains(out, "anonymous async drain stopped after 100 callbacks") {
		t.Fatalf("expected synchronous drain to stop at its callback limit, got exit %d: %s", code, out)
	}
	store, err := sql.Open("sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var jobs int
	if err := store.QueryRow("SELECT COUNT(*) FROM records WHERE object_name = 'AsyncApexJob'").Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 0 {
		t.Fatalf("budget failure persisted %d async job records", jobs)
	}
}

func TestExecMixedDeferredFutureRunsReadyQueueableBeforeDelayedBatch(t *testing.T) {
	root := writeExecFutureProject(t, "68.0", `
		public class Observer implements Queueable {
			public void execute(QueueableContext context) {
				Integer batchRows = [SELECT COUNT() FROM Account WHERE Name='Delayed batch marker'];
				insert new Account(Name='Observed batch rows: ' + batchRows);
			}
		}
		public class InitialJob implements Queueable {
			public void execute(QueueableContext context) {}
		}
		@future public static void later() {
			System.scheduleBatch(new DelayedBatch(), 'Delayed batch', 60, 1);
			System.enqueueJob(new Observer());
		}
	`)
	class := filepath.Join(root, "force-app/main/default/classes/DelayedBatch.cls")
	writeTestFile(t, class, `
		public class DelayedBatch implements Database.Batchable<SObject> {
			public Iterable<SObject> start(Database.BatchableContext context) {
				return new List<SObject>{new Account(Name='Delayed batch marker')};
			}
			public void execute(Database.BatchableContext context, List<SObject> rows) {
				insert rows;
			}
			public void finish(Database.BatchableContext context) {}
		}
	`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion></ApexClass>")
	db := filepath.Join(root, "org.sqlite")
	requireExecFutureProbe(t, root, db, `
		FutureWorker.later();
		System.enqueueJob(new FutureWorker.InitialJob());
	`)
	requireExecFutureProbe(t, root, db, `
		System.assertEquals('Observed batch rows: 0', [SELECT Name FROM Account WHERE Name LIKE 'Observed batch rows:%'].Name);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='Delayed batch marker']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex' AND Status='Completed']);
		System.assertEquals(2, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Completed']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
	`)
}
