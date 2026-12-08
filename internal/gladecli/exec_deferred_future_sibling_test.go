package gladecli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestExecFailedQueueableDoesNotStrandFuture(t *testing.T) {
	root := writeExecFutureProject(t, "67.0", `
		public class FailingQueue implements Queueable {
			public void execute(QueueableContext context) {
				throw new IllegalArgumentException('review queue failure');
			}
		}
		@future public static void later() { insert new Account(Name='review-future-sibling'); }
	`)
	db := filepath.Join(root, "org.sqlite")
	code, out := runExecFutureProbe(t, root, db, "FutureWorker.later(); System.enqueueJob(new FutureWorker.FailingQueue());")
	if code == 0 || !strings.Contains(out, "review queue failure") {
		t.Fatalf("expected Queueable failure, got exit %d: %s", code, out)
	}
	requireExecFutureProbe(t, root, db, `
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Failed']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
		System.assertEquals(0, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Queued']);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-future-sibling']);
	`)
}

func TestExecCommittedQueueableBudgetLeavesRoomForFuture(t *testing.T) {
	root := writeExecFutureProject(t, "67.0", `
		public class Child implements Queueable {
			private Integer remaining;
			public Child(Integer remaining) { this.remaining = remaining; }
			public void execute(QueueableContext context) {
				if (remaining > 1) System.enqueueJob(new Child(remaining - 1));
			}
		}
		@future public static void later() { insert new Account(Name='review-budget-future'); }
	`)
	db := filepath.Join(root, "org.sqlite")
	requireExecFutureProbe(t, root, db, "FutureWorker.later(); System.enqueueJob(new FutureWorker.Child(100));")
	requireExecFutureProbe(t, root, db, `
		System.assertEquals(100, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Completed']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-budget-future']);
	`)
}

func TestExecCommittedQueueableBudgetDoesNotStrandFuture(t *testing.T) {
	root := writeExecFutureProject(t, "67.0", `
		public class Chain implements Queueable {
			private Integer remaining;
			public Chain(Integer remaining) { this.remaining = remaining; }
			public void execute(QueueableContext context) {
				if (remaining > 1) System.enqueueJob(new Chain(remaining - 1));
			}
		}
		@future public static void later() { insert new Account(Name='review-future-sibling'); }
	`)
	t.Run("exact callback limit", func(t *testing.T) {
		db := filepath.Join(t.TempDir(), "org.sqlite")
		requireExecFutureProbe(t, root, db, "System.enqueueJob(new FutureWorker.Chain(100)); FutureWorker.later();")
		requireExecFutureProbe(t, root, db, `
			System.assertEquals(100, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Completed']);
			System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
			System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-future-sibling']);
		`)
	})
	t.Run("exceeds callback limit", func(t *testing.T) {
		db := filepath.Join(t.TempDir(), "org.sqlite")
		code, out := runExecFutureProbe(t, root, db, "System.enqueueJob(new FutureWorker.Chain(101)); FutureWorker.later();")
		if code == 0 || !strings.Contains(out, "anonymous async drain stopped after 100 callbacks") {
			t.Fatalf("expected synchronous drain limit, got exit %d: %s", code, out)
		}
		requireExecFutureProbe(t, root, db, `
			System.assertEquals(100, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Completed']);
			System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Failed']);
			System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
			System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='review-future-sibling']);
		`)
	})
}
