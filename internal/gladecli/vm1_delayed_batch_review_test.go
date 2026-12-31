package gladecli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecCommittedDelayedBatchRunsAndReleasesName(t *testing.T) {
	testExecDelayedBatch(t, "System.scheduleBatch(new DelayedBatch(), 'Delayed batch', 60, 1);", false)
}

func TestExecDeferredFutureDelayedBatchRunsAndReleasesName(t *testing.T) {
	testExecDelayedBatch(t, "DelayedBatch.submit();", false)
}

func TestExecDeferredFutureFailedDelayedBatchReleasesName(t *testing.T) {
	testExecDelayedBatch(t, "DelayedBatch.submit();", true)
}

func testExecDelayedBatch(t *testing.T, submit string, fail bool) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/DelayedBatch.cls")
	source := `public class DelayedBatch implements Database.Batchable<SObject> {
		@future public static void submit() {
			System.scheduleBatch(new DelayedBatch(), 'Delayed batch', 60, 1);
		}
		public Iterable<SObject> start(Database.BatchableContext c) {
			return new List<SObject>{new Account(Name='Delayed batch callback')};
		}
		public void execute(Database.BatchableContext c, List<SObject> rows) { insert rows; }
		public void finish(Database.BatchableContext c) {}
	}`
	if fail {
		source = strings.Replace(source, "insert rows;", "insert rows; System.assert(false, 'failed chunk');", 1)
	}
	writeTestFile(t, class, source)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")

	db := filepath.Join(root, "state.sqlite")
	run := func(source string) {
		t.Helper()
		if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
	}
	run(submit)
	requireSavedSchedule(t, root, db)
	if fail {
		run(`System.assertEquals(0, [SELECT COUNT() FROM CronTrigger WHERE State = 'WAITING']);
            System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'BatchApex' AND Status = 'Completed' AND NumberOfErrors = 1]);
            System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Delayed batch callback']);`)
		run(submit)
		requireSavedSchedule(t, root, db)
		run("System.assertEquals(2, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'BatchApex' AND Status = 'Completed' AND NumberOfErrors = 1]);")
		return
	}
	run(`
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Delayed batch callback']);
		System.assertEquals(0, [SELECT COUNT() FROM CronTrigger WHERE State = 'WAITING']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'BatchApex' AND Status = 'Completed']);
	`)
	run(submit)
	requireSavedSchedule(t, root, db)
	run("System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name = 'Delayed batch callback']);")
}

func TestExecMixedFutureRunsImmediateQueueableBeforeDelayedBatch(t *testing.T) {
	root := writeExecFutureProject(t, "68.0", `
		public class MarkerQueue implements Queueable {
			private String marker;
			public MarkerQueue(String marker) { this.marker = marker; }
			public void execute(QueueableContext context) {
				insert new Account(Name=marker);
			}
		}
		@future public static void later() {
			System.scheduleBatch(new DelayedBatch(), 'review batch order', 60, 1);
			System.enqueueJob(new MarkerQueue('review-immediate-marker'));
		}
	`)
	batch := filepath.Join(root, "force-app/main/default/classes/DelayedBatch.cls")
	writeTestFile(t, batch, `public class DelayedBatch implements Database.Batchable<SObject> {
		public Iterable<SObject> start(Database.BatchableContext context) {
			return new List<SObject>{new Account(Name='review-batch-marker')};
		}
		public void execute(Database.BatchableContext context, List<SObject> rows) {
			System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-immediate-marker']);
			insert rows;
		}
		public void finish(Database.BatchableContext context) {}
	}`)
	writeTestFile(t, batch+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion></ApexClass>")
	db := filepath.Join(root, "org.sqlite")
	requireExecFutureProbe(t, root, db, `
		FutureWorker.later();
		System.enqueueJob(new FutureWorker.MarkerQueue('review-caller-marker'));
	`)
	requireExecFutureProbe(t, root, db, `
        System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-immediate-marker']);
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='review-batch-marker']);
    `)
	requireSavedSchedule(t, root, db)
	requireExecFutureProbe(t, root, db, `
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-immediate-marker']);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-batch-marker']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex' AND Status='Completed']);
		System.assertEquals(0, [SELECT COUNT() FROM CronTrigger WHERE State='WAITING']);
	`)
}
