package gladecli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/vm"
)

func TestExecCommittedAsyncPreservesInterveningSQLiteCommit(t *testing.T) {
	t.Run("saved", func(t *testing.T) { testExecConcurrentCallback(t, false) })
	t.Run("rejected", func(t *testing.T) { testExecConcurrentCallback(t, true) })
}

func testExecConcurrentCallback(t *testing.T, reject bool) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/ConcurrentQueue.cls")
	writeTestFile(t, class, `public class ConcurrentQueue implements Queueable {
		public class Timer implements Schedulable { public void execute(SchedulableContext c) {} }
		public void execute(QueueableContext c) {
			System.debug('Queueable reached barrier');
			insert new Account(Name='Concurrent callback');
		}
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	db := filepath.Join(root, "state.sqlite")
	args := func(source string) []string {
		return []string{"--project", root, "--db", db, "--json", source}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	resume := sync.OnceFunc(func() { close(release) })
	var callbackErr error
	go func() {
		defer close(done)
		callbackErr = runExecWithProjectLoader(ctx, args(`
			System.schedule('Reserved', '0 0 0 1 1 ? 2099', new ConcurrentQueue.Timer());
			Id submitted = System.enqueueJob(new ConcurrentQueue());
			insert new Account(Name='Concurrent submission', Description=submitted);
		`), io.Discard, io.Discard, loadExecProject, func(event vm.DebugEvent) {
			if event.Message == "Queueable reached barrier" {
				close(entered)
				<-release
			}
		})
	}()
	defer func() {
		resume()
		<-done
	}()

	select {
	case <-entered:
	case <-done:
		t.Fatalf("submission stopped before the Queueable reached the barrier: %v", callbackErr)
	case <-ctx.Done():
		t.Fatalf("waiting for Queueable: %v", ctx.Err())
	}
	const assertReserved = `
		System.assertEquals(1, [SELECT COUNT() FROM CronTrigger WHERE CronJobDetail.Name='Reserved' AND State='WAITING']);
		try {
			System.schedule('Reserved', '0 0 0 1 1 ? 2099', new ConcurrentQueue.Timer());
			System.assert(false, 'duplicate schedule accepted');
		} catch (System.AsyncException e) {
			System.assert(e.getMessage().contains('already scheduled for execution'));
		}
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='ScheduledApex' AND Status='Queued']);`
	if err := runExec(ctx, args(assertReserved+`
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Concurrent submission']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Concurrent callback']);
		insert new Contact(LastName='Concurrent writer');
	`), io.Discard); err != nil {
		t.Fatalf("intervening exec: %v", err)
	}

	if reject {
		rejectAsyncRecordInsert(t, db, `NEW.object_name='Account' AND instr(NEW.record_json, '"Concurrent callback"') > 0`)
	}
	resume()
	<-done
	callbacks := 1
	if reject {
		if callbackErr == nil || !strings.Contains(callbackErr.Error(), "injected async save failure") {
			t.Fatalf("expected rejected callback save, got %v", callbackErr)
		}
		callbacks = 0
	} else if callbackErr != nil {
		t.Fatalf("Queueable exec: %v", callbackErr)
	}
	if err := runExec(ctx, args(assertReserved+fmt.Sprintf(`
		List<Account> callers = [SELECT Description FROM Account WHERE Name = 'Concurrent submission'];
		System.assertEquals(1, callers.size(), 'submission Account');
		Id submitted = callers[0].Description;
		System.assertNotEquals(null, submitted, 'submitted Queueable ID');
		System.assertEquals(%[1]d, [SELECT COUNT() FROM Account WHERE Name = 'Concurrent callback'], 'callback Account');
		System.assertEquals(1, [SELECT COUNT() FROM Contact WHERE LastName = 'Concurrent writer'], 'intervening Contact');
		System.assertEquals(%[1]d, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Completed'], 'completed Queueable');
		List<AsyncApexJob> jobs = [SELECT Status FROM AsyncApexJob WHERE Id=:submitted];
		if (%[1]d == 1) {
			System.assertEquals(1, jobs.size(), 'submitted Queueable');
			System.assertEquals('Completed', jobs[0].Status);
		} else if (!jobs.isEmpty()) {
			System.assertEquals('Failed', jobs[0].Status, 'rejected Queueable');
		}
		System.assertEquals(0, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Queued']);
	`, callbacks)), io.Discard); err != nil {
		t.Fatalf("SQLite state after both execs: %v", err)
	}
}
