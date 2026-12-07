package gladecli

import (
	"context"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/vm"
)

func TestExecCommittedAsyncPreservesInterveningSQLiteCommit(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/ConcurrentQueue.cls")
	writeTestFile(t, class, `public class ConcurrentQueue implements Queueable {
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
			insert new Account(Name='Concurrent submission');
			System.enqueueJob(new ConcurrentQueue());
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
	if err := runExec(ctx, args(`
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Concurrent submission']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Concurrent callback']);
		insert new Contact(LastName='Concurrent writer');
	`), io.Discard); err != nil {
		t.Fatalf("intervening exec: %v", err)
	}

	resume()
	<-done
	if callbackErr != nil {
		t.Fatalf("Queueable exec: %v", callbackErr)
	}
	if err := runExec(ctx, args(`
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Concurrent submission'], 'submission Account');
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Concurrent callback'], 'callback Account');
		System.assertEquals(1, [SELECT COUNT() FROM Contact WHERE LastName = 'Concurrent writer'], 'intervening Contact');
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Completed'], 'completed Queueable');
	`), io.Discard); err != nil {
		t.Fatalf("SQLite state after both execs: %v", err)
	}
}
