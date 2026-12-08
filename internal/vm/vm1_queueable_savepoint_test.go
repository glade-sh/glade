package vm

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/ir"
)

func TestRollbackDoesNotReplayDrainedQueueable(t *testing.T) {
	testQueueableRollbackAfterDrain(t, "System.debug('queueable ran');",
		"System.enqueueJob(new SavepointQueueable()); Savepoint checkpoint = Database.setSavepoint();",
		"Database.rollback(checkpoint);",
		[]string{})
}

func TestRollbackCancelsQueueableSubmittedAfterDrain(t *testing.T) {
	testQueueableRollbackAfterDrain(t, "System.debug('queueable ran');",
		"Savepoint checkpoint = Database.setSavepoint(); System.enqueueJob(new SavepointQueueable());",
		"System.enqueueJob(new SavepointQueueable()); Database.rollback(checkpoint);",
		[]string{})
}

func TestRollbackPreservesPendingQueueableFromBeforeDrain(t *testing.T) {
	testQueueableRollbackAfterDrain(t, "System.debug('queueable ran');",
		"System.enqueueJob(new SavepointQueueable(), 1); Savepoint checkpoint = Database.setSavepoint(); System.enqueueJob(new SavepointQueueable());",
		"System.enqueueJob(new SavepointQueueable()); Database.rollback(checkpoint);",
		[]string{"queueable ran"})
}

func TestRollbackRetainsCompletedQueueableDML(t *testing.T) {
	machine := testQueueableRollbackAfterDrain(t, "insert new Account(Name='From callback'); System.debug('queueable ran');",
		"System.enqueueJob(new SavepointQueueable()); Savepoint checkpoint = Database.setSavepoint();",
		"insert new Account(Name='Caller'); Database.rollback(checkpoint);", nil)
	check, err := CompileAnonymous(`System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'From callback']);
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Caller']);`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(check); err != nil {
		t.Fatal(err)
	}
}

func TestCommittedQueueableFinalizerCannotRollBackBodySavepoint(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	registerQueueableWorkerForMethodTest(t, machine, "Worker", `
		RollbackFinalizer callback = new RollbackFinalizer();
		callback.checkpoint = Database.setSavepoint();
		insert new Account(Name='Body');
		System.attachFinalizer(callback);
	`)
	finalize, err := CompileAnonymous(`
		insert new Account(Name='Finalizer');
		try { Database.rollback(this.checkpoint); } catch (Exception e) {}
		throw new IllegalArgumentException('finalizer failed');
	`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name:       "RollbackFinalizer",
		Interfaces: []string{"Finalizer"},
		Fields:     map[string]Field{"checkpoint": {Name: "checkpoint", Type: "Savepoint"}},
		Methods: map[string]Method{"execute": {
			Name: "RollbackFinalizer.execute", ClassName: "RollbackFinalizer", ReturnType: "void",
			Params: []Param{{Name: "ctx", Type: "FinalizerContext"}}, Program: finalize,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	enqueue, err := CompileAnonymous("System.enqueueJob(new Worker());")
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(enqueue)
	if err != nil {
		t.Fatal(err)
	}
	err = machine.DrainCommittedAsync(&result, func() error { return nil })
	if err == nil || !strings.Contains(err.Error(), "finalizer failed") {
		t.Fatalf("drain error = %v, want finalizer failure", err)
	}
	if got := countRecordsByName(t, org, "Account", "Body"); got != 1 {
		t.Errorf("body records = %d, want 1", got)
	}
	if got := countRecordsByName(t, org, "Account", "Finalizer"); got != 0 {
		t.Errorf("finalizer records = %d, want 0", got)
	}
}

func testQueueableRollbackAfterDrain(t *testing.T, body, beforeDrain, afterDrain string, want []string) *VM {
	t.Helper()
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)

	compile := func(source string) ir.Program {
		t.Helper()
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	if err := machine.RegisterClass(Class{
		Name:       "SavepointQueueable",
		Interfaces: []string{"Queueable"},
		Methods: map[string]Method{"execute": {
			Name:       "SavepointQueueable.execute",
			ClassName:  "SavepointQueueable",
			ReturnType: "void",
			Params:     []Param{{Name: "context", Type: "QueueableContext"}},
			Program:    compile(body),
		}},
	}); err != nil {
		t.Fatal(err)
	}
	submission, err := machine.Execute(compile(beforeDrain))
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.DrainAsync(&submission); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(submission.Debug, []string{"queueable ran"}) {
		t.Fatalf("first drain debug = %v, want one callback", submission.Debug)
	}
	rollback, err := machine.Execute(compile(afterDrain))
	if err != nil {
		t.Fatal(err)
	}
	machine.AdvanceDeterministicTime(time.Minute)
	if err := machine.DrainAsync(&rollback); err != nil {
		t.Fatal(err)
	}
	if want != nil && !slices.Equal(rollback.Debug, want) {
		t.Fatalf("after rollback drain debug = %v, want %v", rollback.Debug, want)
	}
	return machine
}
