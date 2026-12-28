package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// Every rollback of the org must roll async runtime state back with it, on
// both org rollback mechanisms: a copy-on-write snapshot and the journal.
var asyncLedgerOrgRollbacks = []string{"snapshot", "journal"}

type asyncLedgerFixture struct {
	t       *testing.T
	machine *VM
	org     *storage.OrgState
}

func newAsyncLedgerFixture(t *testing.T, orgRollback string, istest bool) *asyncLedgerFixture {
	t.Helper()
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	if orgRollback == "journal" {
		machine.SetIsolationJournal(storage.NewIsolationJournal(&org))
	}
	if istest {
		machine.EnableTestContext()
	}
	fixture := &asyncLedgerFixture{t: t, machine: machine, org: &org}
	registerQueueableWorkerForMethodTest(t, machine, "LedgerWorker", "insert new Account(Name = 'Ledger worker');")
	if err := machine.RegisterClass(Class{
		Name: "LedgerSchedule", Interfaces: []string{"Schedulable"},
		Methods: map[string]Method{"execute": {
			Name: "LedgerSchedule.execute", ClassName: "LedgerSchedule", ReturnType: "void",
			Params: []Param{{Name: "context", Type: "SchedulableContext"}}, Program: fixture.compile("System.debug('scheduled');"),
		}},
		Constructors: []Method{{Name: "LedgerSchedule.<init>", ClassName: "LedgerSchedule", ReturnType: "void", IsConstructor: true}},
	}); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (fixture *asyncLedgerFixture) compile(source string) ir.Program {
	fixture.t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		fixture.t.Fatal(err)
	}
	return program
}

func (fixture *asyncLedgerFixture) run(source string) Result {
	fixture.t.Helper()
	var result Result
	var err error
	if fixture.machine.testContext != nil {
		result, err = fixture.machine.ExecuteTestInClass(fixture.compile(source), "AsyncLedgerTest")
	} else {
		result, err = fixture.machine.Execute(fixture.compile(source))
	}
	if err != nil {
		fixture.t.Fatal(err)
	}
	return result
}

func (fixture *asyncLedgerFixture) registerBatch(name, execute, finish string) {
	fixture.t.Helper()
	context := []Param{{Name: "context", Type: "Database.BatchableContext"}}
	if err := fixture.machine.RegisterClass(Class{
		Name: name, Interfaces: []string{"Database.Batchable<Integer>"},
		Methods: map[string]Method{
			"start": {Name: name + ".start", ClassName: name, ReturnType: "Iterable<Integer>", Params: context,
				Program: fixture.compile("return new List<Integer>{1};")},
			"execute": {Name: name + ".execute", ClassName: name, ReturnType: "void",
				Params: append(context, Param{Name: "scope", Type: "List<Integer>"}), Program: fixture.compile(execute)},
			"finish": {Name: name + ".finish", ClassName: name, ReturnType: "void", Params: context, Program: fixture.compile(finish)},
		},
		Constructors: []Method{{Name: name + ".<init>", ClassName: name, ReturnType: "void", IsConstructor: true}},
	}); err != nil {
		fixture.t.Fatal(err)
	}
}

// registerImmediateSubscriber adds a publish-immediately event with one trigger
// per body, each in its own transaction.
func (fixture *asyncLedgerFixture) registerImmediateSubscriber(bodies ...string) {
	fixture.t.Helper()
	const event = "LedgerSignal__e"
	fixture.org.Objects[event] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: event, KeyPrefix: "e00", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}},
		Records:    map[storage.ID]storage.Record{},
	}
	for i, body := range bodies {
		if err := fixture.machine.RegisterTrigger(Trigger{
			Name: fmt.Sprintf("LedgerSubscriber%d", i+1), Object: event, Timing: triggerTimingAfter, Operation: "insert",
			Program: fixture.compile(body),
		}); err != nil {
			fixture.t.Fatal(err)
		}
	}
}

func (fixture *asyncLedgerFixture) rowStates(objectName, field string) []string {
	var states []string
	for _, record := range fixture.org.Objects[objectName].Records {
		if !record.System.IsDeleted {
			states = append(states, record.Fields[field].String)
		}
	}
	return states
}

func (fixture *asyncLedgerFixture) expectRows(objectName, field string, want ...string) {
	fixture.t.Helper()
	got := fixture.rowStates(objectName, field)
	if len(got) != len(want) {
		fixture.t.Fatalf("%s.%s rows = %v, want %v", objectName, field, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			fixture.t.Fatalf("%s.%s rows = %v, want %v", objectName, field, got, want)
		}
	}
}

func (fixture *asyncLedgerFixture) expectPending(want int) {
	fixture.t.Helper()
	if got := len(*fixture.machine.pendingAsyncQueue()); got != want {
		fixture.t.Fatalf("pending callbacks = %d, want %d", got, want)
	}
}

// The general sequence for each kind of async state: savepoint, mutation,
// rollback. The state must match the savepoint whichever way the org itself
// rolls back. Rolling back a savepoint discards the work submitted after it;
// the duplicate-signature rows are queueable_signature_failure.json and the
// pause rows apex_release_gates/org.tsv PjProbe62, PjProbe63 and PjProbe67.
func TestSavepointRollbackRestoresAsyncState(t *testing.T) {
	signed := `AsyncOptions options = new AsyncOptions();
		options.setDuplicateSignature(QueueableDuplicateSignature.builder().addString('ledger').build());`
	cases := []struct {
		name   string
		istest bool
		source string
		check  func(*asyncLedgerFixture)
	}{
		{name: "queueable submission", source: `
			Savepoint sp = Database.setSavepoint();
			System.enqueueJob(new LedgerWorker());
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(0); f.expectRows("AsyncApexJob", "Status") }},
		{name: "queueable submission in a test", istest: true, source: `
			Savepoint sp = Database.setSavepoint();
			System.enqueueJob(new LedgerWorker());
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(0); f.expectRows("AsyncApexJob", "Status") }},
		{name: "queueable abort", istest: true, source: `
			Id jobId = System.enqueueJob(new LedgerWorker());
			Savepoint sp = Database.setSavepoint();
			System.abortJob(jobId);
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(1); f.expectRows("AsyncApexJob", "Status", "Queued") }},
		{name: "signature reservation", source: signed + `
			Savepoint sp = Database.setSavepoint();
			System.enqueueJob(new LedgerWorker(), options);
			Database.rollback(sp);
			System.enqueueJob(new LedgerWorker(), options);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(1); f.expectRows("AsyncApexJob", "Status", "Queued") }},
		// Review finding: the aborted submission is no longer queued when the
		// rollback looks for signatures to release.
		{name: "signature of an aborted submission", istest: true, source: signed + `
			Savepoint sp = Database.setSavepoint();
			Id jobId = System.enqueueJob(new LedgerWorker(), options);
			System.abortJob(jobId);
			Database.rollback(sp);
			System.enqueueJob(new LedgerWorker(), options);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(1); f.expectRows("AsyncApexJob", "Status", "Queued") }},
		{name: "signature held from before the savepoint", istest: true, source: signed + `
			System.enqueueJob(new LedgerWorker(), options);
			Savepoint sp = Database.setSavepoint();
			Database.rollback(sp);
			try {
				System.enqueueJob(new LedgerWorker(), options);
				System.assert(false, 'expected the earlier submission to keep its signature');
			} catch (DuplicateMessageException e) {
			}`,
			check: func(f *asyncLedgerFixture) { f.expectPending(1) }},
		{name: "schedule", istest: true, source: `
			Savepoint sp = Database.setSavepoint();
			System.schedule('Ledger nightly', '0 0 1 * * ?', new LedgerSchedule());
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(0); f.expectRows("CronTrigger", "State") }},
		// Review finding: pause and resume wrote through the record map a
		// snapshot savepoint shares.
		{name: "cron pause", istest: true, source: `
			Id cronId = System.schedule('Ledger nightly', '0 0 1 * * ?', new LedgerSchedule());
			Savepoint sp = Database.setSavepoint();
			System.pauseJobById(cronId);
			System.assertEquals('PAUSED', [SELECT State FROM CronTrigger WHERE Id = :cronId].State);
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectRows("CronTrigger", "State", "WAITING") }},
		{name: "cron resume", istest: true, source: `
			Id cronId = System.schedule('Ledger nightly', '0 0 1 * * ?', new LedgerSchedule());
			System.pauseJobById(cronId);
			Savepoint sp = Database.setSavepoint();
			System.resumeJobById(cronId);
			System.assertEquals('WAITING', [SELECT State FROM CronTrigger WHERE Id = :cronId].State);
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectRows("CronTrigger", "State", "PAUSED") }},
		{name: "scheduled job abort", istest: true, source: `
			Id cronId = System.schedule('Ledger nightly', '0 0 1 * * ?', new LedgerSchedule());
			Savepoint sp = Database.setSavepoint();
			System.abortJob(cronId);
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(1); f.expectRows("CronTrigger", "State", "WAITING") }},
		{name: "batch submission", source: `
			Savepoint sp = Database.setSavepoint();
			Database.executeBatch(new LedgerBatch(), 1);
			Database.rollback(sp);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(0); f.expectRows("AsyncApexJob", "Status") }},
		{name: "nested savepoints", istest: true, source: `
			Savepoint spOuter = Database.setSavepoint();
			Id first = System.enqueueJob(new LedgerWorker());
			Savepoint spInner = Database.setSavepoint();
			System.abortJob(first);
			System.enqueueJob(new LedgerWorker());
			Database.rollback(spInner);
			System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE Status = 'Queued']);
			Database.rollback(spOuter);`,
			check: func(f *asyncLedgerFixture) { f.expectPending(0); f.expectRows("AsyncApexJob", "Status") }},
	}
	for _, test := range cases {
		for _, orgRollback := range asyncLedgerOrgRollbacks {
			t.Run(test.name+"/"+orgRollback, func(t *testing.T) {
				fixture := newAsyncLedgerFixture(t, orgRollback, test.istest)
				fixture.registerBatch("LedgerBatch", "System.debug('execute');", "System.debug('finish');")
				fixture.run(test.source)
				test.check(fixture)
			})
		}
	}
}

// Review finding: a callback drained inside a savepoint is its own committed
// transaction, so the rollback keeps its Completed row and does not run it
// again. No native row exists: a platform savepoint cannot span a callback.
func TestSavepointRollbackKeepsDrainedQueueableCompleted(t *testing.T) {
	for _, orgRollback := range asyncLedgerOrgRollbacks {
		t.Run(orgRollback, func(t *testing.T) {
			fixture := newAsyncLedgerFixture(t, orgRollback, false)
			registerQueueableWorkerForMethodTest(t, fixture.machine, "DebugWorker", "System.debug('queueable ran');")
			submission := fixture.run("System.enqueueJob(new DebugWorker()); Savepoint checkpoint = Database.setSavepoint();")
			if err := fixture.machine.DrainAsync(&submission); err != nil {
				t.Fatal(err)
			}
			fixture.expectRows("AsyncApexJob", "Status", "Completed")
			rollback := fixture.run("Database.rollback(checkpoint);")
			fixture.expectPending(0)
			fixture.expectRows("AsyncApexJob", "Status", "Completed")
			if err := fixture.machine.DrainAsync(&rollback); err != nil {
				t.Fatal(err)
			}
			if len(rollback.Debug) != 0 {
				t.Fatalf("debug after rollback = %v, want no second run", rollback.Debug)
			}
		})
	}
}

// Review finding: a failed Batch Apex phase rolls its submissions back with
// their rows on the plain drain as well as the committed one.
func TestFailedBatchPhaseDiscardsSubmittedCallback(t *testing.T) {
	const submitAndFail = "System.enqueueJob(new LedgerWorker()); throw new IllegalArgumentException('batch phase failed');"
	for _, phase := range []string{"execute", "finish"} {
		for _, drain := range []string{"drain", "committed"} {
			t.Run(phase+"/"+drain, func(t *testing.T) {
				fixture := newAsyncLedgerFixture(t, "snapshot", false)
				bodies := map[string]string{"execute": "System.debug('execute');", "finish": "System.debug('finish');"}
				bodies[phase] = submitAndFail
				fixture.registerBatch("FailingBatch", bodies["execute"], bodies["finish"])
				result := fixture.run("Database.executeBatch(new FailingBatch(), 1);")
				var err error
				if drain == "committed" {
					err = fixture.machine.DrainCommittedAsync(&result, func() error { return nil })
				} else if err = fixture.machine.DrainAsync(&result); err == nil || !strings.Contains(err.Error(), "batch phase failed") {
					t.Fatalf("drain error = %v", err)
				}
				if drain == "committed" && err != nil {
					t.Fatal(err)
				}
				if got := pendingQueueableCount(fixture.machine, "LedgerWorker"); got != 0 {
					t.Fatalf("pending LedgerWorker callbacks = %d, want 0", got)
				}
				for _, record := range fixture.org.Objects["AsyncApexJob"].Records {
					if record.Fields["JobType"].String == "Queueable" {
						t.Fatalf("rolled-back submission kept its row with status %q", record.Fields["Status"].String)
					}
				}
				if err := fixture.machine.DrainAsync(&result); err != nil {
					t.Fatal(err)
				}
				if count := countRecordsByName(t, *fixture.org, "Account", "Ledger worker"); count != 0 {
					t.Fatalf("Accounts inserted by the rolled-back worker = %d, want 0", count)
				}
			})
		}
	}
}

func TestPublisherSavepointRollsBackSubscriberAndCallbackTogether(t *testing.T) {
	for _, mode := range asyncLedgerOrgRollbacks {
		t.Run(mode, func(t *testing.T) {
			f := newAsyncLedgerFixture(t, mode, false)
			f.machine.ensureAsyncObjects()
			f.registerImmediateSubscriber("insert new Account(Name='Subscriber'); System.enqueueJob(new LedgerWorker());")
			result := f.run("Savepoint s = Database.setSavepoint(); EventBus.publish(new LedgerSignal__e()); Database.rollback(s);")
			var jobs []string
			if mode == "journal" {
				jobs = []string{"Queued"} // The independent journal retains the subscriber's writes.
			}
			f.expectRows("AsyncApexJob", "Status", jobs...)
			want := len(jobs)
			f.expectPending(want)
			if err := f.machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			for _, record := range []string{"Subscriber", "Ledger worker"} {
				if got := countRecordsByName(t, *f.org, "Account", record); got != want {
					t.Errorf("%s records = %d, want %d", record, got, want)
				}
			}
		})
	}
}

// Review finding: the subscriber of an immediately published event commits
// apart from its publisher, so the publisher's failure keeps the subscriber's
// callback with its row. PE08A and PE08F (platform_event_flow_elements) record
// that an immediate event survives its publisher's rollback.
func TestFailedPublisherKeepsSubscriberCallback(t *testing.T) {
	const publishAndFail = "EventBus.publish(new LedgerSignal__e()); throw new IllegalArgumentException('publisher failed');"
	cases := []struct {
		name   string
		submit string
	}{
		{name: "queueable", submit: "System.enqueueJob(new Publisher());"},
		{name: "queueable with finalizer", submit: "System.enqueueJob(new FinalizedPublisher());"},
		{name: "batch execute", submit: "Database.executeBatch(new PublishingBatch(), 1);"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fixture := newAsyncLedgerFixture(t, "snapshot", false)
			fixture.registerImmediateSubscriber("System.enqueueJob(new LedgerWorker());")
			registerQueueableWorkerForMethodTest(t, fixture.machine, "Publisher", publishAndFail)
			registerQueueableWorkerForMethodTest(t, fixture.machine, "FinalizedPublisher", "System.attachFinalizer(new PublisherFinalizer()); "+publishAndFail)
			if err := fixture.machine.RegisterClass(Class{
				Name: "PublisherFinalizer", Interfaces: []string{"Finalizer"},
				Methods: map[string]Method{"execute": {
					Name: "PublisherFinalizer.execute", ClassName: "PublisherFinalizer", ReturnType: "void",
					Params: []Param{{Name: "context", Type: "FinalizerContext"}}, Program: fixture.compile("System.debug('finalizer');"),
				}},
				Constructors: []Method{{Name: "PublisherFinalizer.<init>", ClassName: "PublisherFinalizer", ReturnType: "void", IsConstructor: true}},
			}); err != nil {
				t.Fatal(err)
			}
			fixture.registerBatch("PublishingBatch", publishAndFail, "System.debug('finish');")
			result := fixture.run(test.submit)
			// The drain reports the publisher's failure after its siblings ran.
			_ = fixture.machine.DrainCommittedAsync(&result, func() error { return nil })
			if err := fixture.machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			if count := countRecordsByName(t, *fixture.org, "Account", "Ledger worker"); count != 1 {
				t.Fatalf("Accounts inserted by the subscriber's worker = %d, want 1", count)
			}
			completed := 0
			for _, record := range fixture.org.Objects["AsyncApexJob"].Records {
				if record.Fields["ApexClassName"].String == "LedgerWorker" && record.Fields["Status"].String == "Completed" {
					completed++
				}
			}
			if completed != 1 {
				t.Fatalf("Completed LedgerWorker rows = %d, want 1", completed)
			}
		})
	}
}

// Review finding: a subscriber that fails rolls back its own transaction, so
// its writes go and the callback it submitted before failing never runs.
func TestFailedSubscriberDiscardsItsCallback(t *testing.T) {
	cases := []struct {
		name      string
		publisher string
	}{
		{name: "uncaught", publisher: "EventBus.publish(new LedgerSignal__e());"},
		{name: "caught by the publisher", publisher: "try { EventBus.publish(new LedgerSignal__e()); } catch (Exception e) { System.debug('caught'); }"},
	}
	for _, test := range cases {
		for _, orgRollback := range asyncLedgerOrgRollbacks {
			t.Run(test.name+"/"+orgRollback, func(t *testing.T) {
				fixture := newAsyncLedgerFixture(t, orgRollback, false)
				fixture.registerImmediateSubscriber("insert new Account(Name = 'Subscriber write'); System.enqueueJob(new LedgerWorker()); throw new IllegalArgumentException('subscriber failed');")
				registerQueueableWorkerForMethodTest(t, fixture.machine, "Publisher", test.publisher)
				result := fixture.run("System.enqueueJob(new Publisher());")
				_ = fixture.machine.DrainCommittedAsync(&result, func() error { return nil })
				if err := fixture.machine.DrainAsync(&result); err != nil {
					t.Fatal(err)
				}
				if got := pendingQueueableCount(fixture.machine, "LedgerWorker"); got != 0 {
					t.Fatalf("pending LedgerWorker callbacks = %d, want 0", got)
				}
				if count := countRecordsByName(t, *fixture.org, "Account", "Ledger worker"); count != 0 {
					t.Fatalf("Accounts inserted by the failed subscriber's worker = %d, want 0", count)
				}
				if count := countRecordsByName(t, *fixture.org, "Account", "Subscriber write"); count != 0 {
					t.Fatalf("Accounts inserted by the failed subscriber = %d, want 0", count)
				}
				for _, record := range fixture.org.Objects["AsyncApexJob"].Records {
					if record.Fields["ApexClassName"].String == "LedgerWorker" {
						t.Fatalf("failed subscriber kept its LedgerWorker row with status %q", record.Fields["Status"].String)
					}
				}
			})
		}
	}
}

// Review finding: each trigger of the event is its own transaction, so one that
// fails keeps the record, callback and email of one that already completed.
func TestFailedSubscriberKeepsCompletedSubscriber(t *testing.T) {
	for name, publisher := range map[string]string{
		"uncaught":                "EventBus.publish(new LedgerSignal__e());",
		"caught by the publisher": "try { EventBus.publish(new LedgerSignal__e()); } catch (Exception e) { System.debug('caught'); }",
	} {
		for _, orgRollback := range asyncLedgerOrgRollbacks {
			t.Run(name+"/"+orgRollback, func(t *testing.T) {
				fixture := newAsyncLedgerFixture(t, orgRollback, false)
				fixture.registerImmediateSubscriber(
					"insert new Account(Name = 'Completed subscriber'); System.enqueueJob(new LedgerWorker());"+rollbackTestEmail("completed"),
					"insert new Account(Name = 'Failed subscriber');"+rollbackTestEmail("failed")+"throw new IllegalArgumentException('subscriber failed');",
				)
				registerQueueableWorkerForMethodTest(t, fixture.machine, "Publisher", publisher)
				result := fixture.run("System.enqueueJob(new Publisher());")
				_ = fixture.machine.DrainCommittedAsync(&result, func() error { return nil })
				var subjects []string
				for _, email := range fixture.machine.capturedEmails {
					subjects = append(subjects, email.Subject)
				}
				if len(subjects) != 1 || subjects[0] != "completed" {
					t.Errorf("captured subjects = %q, want only the completed subscriber's", subjects)
				}
				if err := fixture.machine.DrainAsync(&result); err != nil {
					t.Fatal(err)
				}
				for account, want := range map[string]int{"Completed subscriber": 1, "Ledger worker": 1, "Failed subscriber": 0} {
					if count := countRecordsByName(t, *fixture.org, "Account", account); count != want {
						t.Errorf("Accounts named %q = %d, want %d", account, count, want)
					}
				}
			})
		}
	}
}

// A statement that fails rolls back the callbacks its triggers submitted.
func TestFailedStatementDiscardsTriggerSubmission(t *testing.T) {
	for _, orgRollback := range asyncLedgerOrgRollbacks {
		t.Run(orgRollback, func(t *testing.T) {
			fixture := newAsyncLedgerFixture(t, orgRollback, false)
			if err := fixture.machine.RegisterTrigger(Trigger{
				Name: "SubmitThenReject", Object: "Account", Timing: triggerTimingAfter, Operation: "insert",
				Program: fixture.compile("System.enqueueJob(new LedgerWorker()); Trigger.new[0].addError('rejected');"),
			}); err != nil {
				t.Fatal(err)
			}
			fixture.run(`
				try {
					insert new Account(Name = 'Rejected');
					System.assert(false, 'expected the insert to fail');
				} catch (DmlException e) {
				}`)
			fixture.expectPending(0)
			fixture.expectRows("AsyncApexJob", "Status")
		})
	}
}

// NATIVE retry_worker_reservations/org.tsv:114-145. A refused save
// releases the job and its charge but retains the transaction reservation.
func TestSaveAttemptQueueableReservation(t *testing.T) {
	const options = `AsyncOptions options=new AsyncOptions();
		options.setDuplicateSignature(QueueableDuplicateSignature.builder().addString('reserved').build());`
	for _, mode := range asyncLedgerOrgRollbacks {
		t.Run(mode, func(t *testing.T) {
			f := newAsyncLedgerFixture(t, mode, true)
			body := f.compile(options + `
				if (Trigger.new[0].Name=='refuse') {
					System.enqueueJob(new LedgerWorker(),options);
					Trigger.new[0].addError('refused');
				}`)
			if err := f.machine.RegisterTrigger(Trigger{Name: "Reserve", Object: "Account", Timing: triggerTimingBefore, Operation: "insert", Program: body}); err != nil {
				t.Fatal(err)
			}
			f.run(options + `
				Savepoint p=Database.setSavepoint();
				try { insert new Account(Name='refuse'); System.assert(false); }
				catch (DmlException e) { System.assertEquals('refused',e.getDmlMessage(0)); }
				System.assertEquals(0,Limits.getQueueableJobs());
				try { System.enqueueJob(new LedgerWorker(),options); System.assert(false); }
				catch (System.DuplicateMessageException expected) {}
				System.assertEquals(0,Limits.getQueueableJobs());
				Database.rollback(p);
				System.enqueueJob(new LedgerWorker(),options);
				System.assertEquals(1,Limits.getQueueableJobs());`)
			f.expectPending(1)
		})
	}
}

func TestSaveAttemptMergeKeepsSubscriber(t *testing.T) {
	for _, mode := range asyncLedgerOrgRollbacks {
		t.Run(mode, func(t *testing.T) {
			f := newAsyncLedgerFixture(t, mode, false)
			f.registerImmediateSubscriber("insert new Account(Name='independent'); System.enqueueJob(new LedgerWorker());")
			body := f.compile("EventBus.publish(new LedgerSignal__e()); insert new Account(Name='discard'); Trigger.old[0].addError('refused');")
			if err := f.machine.RegisterTrigger(Trigger{Name: "BeforeRemove", Object: "Account", Timing: triggerTimingBefore, Operation: "delete", Program: body}); err != nil {
				t.Fatal(err)
			}
			result := f.run(`Account a=new Account(Name='parent'), b=new Account(Name='loser');
			insert new Account[]{a,b};
			a.Name='edit';
			Database.MergeResult saved=Database.merge(a,b,false);
			System.assertEquals(false,saved.isSuccess());
			System.assertEquals('edit',a.Name);
			System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='parent']);
			System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='loser']);
			System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name='discard']);
			System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='independent']);`)
			f.expectPending(1)
			if err := f.machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			if got := countRecordsByName(t, *f.org, "Account", "Ledger worker"); got != 1 {
				t.Errorf("worker writes %d", got)
			}
		})
	}
}

// A later root fails after an earlier one published an immediate event.
// The tree rolls back as one save. The subscriber committed separately.
func TestSaveAttemptTreeKeepsSubscriber(t *testing.T) {
	for _, mode := range asyncLedgerOrgRollbacks {
		t.Run(mode, func(t *testing.T) {
			f := newAsyncLedgerFixture(t, mode, false)
			f.registerImmediateSubscriber("insert new Account(Name='independent'); System.enqueueJob(new LedgerWorker());")
			body := f.compile(`
				if (Trigger.new[0].Name=='publish') EventBus.publish(new LedgerSignal__e());
				if (Trigger.new[0].Name=='reject') Trigger.new[0].addError('refused');`)
			if err := f.machine.RegisterTrigger(Trigger{Name: "CheckRoot", Object: "Account", Timing: triggerTimingAfter, Operation: "insert", Program: body}); err != nil {
				t.Fatal(err)
			}
			f.run(`
				insert new Account(Name='earlier');
				Account first=new Account(Name='publish'),last=new Account(Name='reject');
				Database.NestedSaveResult[] saved=Database.treeSave(new Account[]{first,last});
				System.assert(saved[0].isSuccess());
				System.assert(!saved[1].isSuccess());
				System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name IN ('publish','reject')]);
				System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='earlier']);
				System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='independent']);
				insert new Account(Name='later');`)
			f.expectPending(1)
		})
	}
}

// NATIVE conversion_and_controller_results/org.tsv:154-185. The result
// and exception indexes belong to the input leads. The immediate subscriber
// is a separate transaction, as in the publisher rollback controls.
func TestSaveAttemptLeadKeepsSubscriber(t *testing.T) {
	for _, mode := range asyncLedgerOrgRollbacks {
		for _, atomic := range []bool{false, true} {
			name, save, count := "partial", `
				Database.LeadConvertResult[] saved=Database.convertLead(rows,false);
				System.assert(saved[0].isSuccess());
				System.assertEquals(false,saved[1].isSuccess());`, "1"
			if atomic {
				name, save, count = "atomic", `
				try { Database.convertLead(rows,true); System.assert(false); }
				catch(DmlException e) { System.assertEquals(1,e.getDmlIndex(0)); }`, "0"
			}
			t.Run(mode+"/"+name, func(t *testing.T) {
				f := newAsyncLedgerFixture(t, mode, false)
				*f.org = testLeadConvertOrg()
				f.registerImmediateSubscriber("insert new Account(Name='independent'); System.enqueueJob(new LedgerWorker());")
				body := f.compile(`
					if (Trigger.new[0].Company=='reject') {
						EventBus.publish(new LedgerSignal__e());
						Trigger.new[0].addError('refused');
					}`)
				if err := f.machine.RegisterTrigger(Trigger{Name: "CheckLead", Object: "Lead", Timing: triggerTimingAfter, Operation: "update", Program: body}); err != nil {
					t.Fatal(err)
				}
				f.run(`
					insert new Account(Name='earlier');
					Lead a=new Lead(LastName='first',Company='good',Status='Open');
					Lead b=new Lead(LastName='second',Company='reject',Status='Open');
					insert new Lead[]{a,b};
					List<Database.LeadConvert> rows=new List<Database.LeadConvert>();
					for (Lead l:new Lead[]{a,b}){
						Database.LeadConvert c=new Database.LeadConvert();
						c.setLeadId(l.Id); c.setConvertedStatus('Qualified');
						c.setDoNotCreateOpportunity(true); rows.add(c);
					}` + save + `
					System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name='reject']);
					System.assertEquals(` + count + `,[SELECT COUNT() FROM Account WHERE Name='good']);
					System.assertEquals(` + count + `,[SELECT COUNT() FROM Contact]);
					System.assertEquals(` + count + `,[SELECT COUNT() FROM Lead WHERE IsConverted=true]);
					System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='earlier']);
					System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='independent']);
					insert new Account(Name='later');`)
				f.expectPending(1)
			})
		}
	}
}
