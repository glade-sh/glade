package gladecli

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/testutil"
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
	for _, api := range testutil.NativeCaptureAPIs() {
		t.Run(api, func(t *testing.T) {
			rows, err := testutil.ReadVersionedNativeTable("../apextest/testdata/conformance/callout_uncommitted_work/native", api, "anonymous", "id\tvalue", "anonymous")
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

func runExecFinalizerCapture(t *testing.T, family string, want []string, replay func(*testing.T, string)) {
	t.Helper()
	rows := testutil.ReadCaptureTSV(t, filepath.Join("testdata", family, "org.tsv"))
	counts := make(map[string]int)
	for i, row := range rows[1:] {
		if !slices.Equal(row[1:], want) {
			t.Fatalf("%s/org.tsv:%d: got %q, want %q", family, i+2, row[1:], want)
		}
		counts[row[0]]++
	}
	apis := testutil.ApexCaptureAPIs()
	if len(counts) != len(apis) {
		t.Fatalf("%s: captured %d APIs, want %d", family, len(counts), len(apis))
	}
	for _, api := range apis {
		repeats := 2
		if api == "67.0" {
			repeats++ // Original observation plus the two submissions in the sweep.
		}
		if counts[api] != repeats {
			t.Fatalf("%s: API %s has %d observations, want %d", family, api, counts[api], repeats)
		}
		t.Run(api, func(t *testing.T) { replay(t, api) })
	}
}

// Replay the same submission and readback in independent CLI and Tooling orgs.
func replayExecFinalizer(t *testing.T, root, api, submit, verify string) string {
	t.Helper()
	t.Run("ToolingGET", func(t *testing.T) {
		_, index, err := loadProjectIndex(root)
		if err != nil {
			t.Fatal(err)
		}
		org := storageBaseline()
		org.APIVersion = api
		handler := server.New(&org)
		defer handler.Close()
		handler.SetProjectIndex(index)
		for _, body := range []string{submit, verify} {
			rec := httptest.NewRecorder()
			path := "/services/data/v" + api + "/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(body)
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			var result struct{ Compiled, Success bool }
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || !result.Compiled || !result.Success {
				t.Fatalf("Tooling GET: HTTP %d: %s", rec.Code, rec.Body)
			}
		}
	})
	db := filepath.Join(root, "state.sqlite")
	requireExecFutureProbe(t, root, db, submit)
	requireExecFutureProbe(t, root, db, verify)
	return db
}

func TestExecQueueableWritesSurviveFinalizerFailure(t *testing.T) {
	// Tooling Execute Anonymous, APIs 50.0–68.0: testdata/deferred_finalizer_failure/org.tsv.
	runExecFinalizerCapture(t, "deferred_finalizer_failure", []string{
		"FutureWorker.submit();", "Completed", "Completed", "0", "", "1", "0",
	}, func(t *testing.T, api string) {
		root := writeExecFutureProject(t, api, `
		public class CallbackException extends Exception {}
		public class Job implements Queueable, Finalizer {
			public void execute(QueueableContext context) {
				insert new Account(Name='Queueable body');
				System.attachFinalizer(this);
			}
			public void execute(FinalizerContext context) {
				insert new Account(Name='Queueable finalizer');
				throw new CallbackException('G6|finalizer');
			}
		}
		@future public static void submit() { System.enqueueJob(new Job()); }
	`)
		db := replayExecFinalizer(t, root, api, "FutureWorker.submit();", `
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Queueable body']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Queueable finalizer']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Completed' AND NumberOfErrors = 0 AND ExtendedStatus = null]);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Future' AND Status = 'Completed']);
	`)
		if seq := assertDryRunAccounts(t, db, "Queueable body").IDSequences["Account"]; seq != 2 {
			t.Fatalf("Account sequence after body and rolled-back finalizer inserts = %d, want 2", seq)
		}
	})
}

func TestExecFinalizerRollbackToBodySavepoint(t *testing.T) {
	// Tooling Execute Anonymous, APIs 50.0–68.0: testdata/deferred_finalizer_savepoint/org.tsv.
	runExecFinalizerCapture(t, "deferred_finalizer_savepoint", []string{
		"GladeFinalSavepointCheck.submit();", "Completed", "Failed", "0", "Not Serializable: System.Savepoint", "0",
	}, func(t *testing.T, api string) {
		root := writeExecFutureProject(t, api, "")
		const class = "GladeFinalSavepointCheck"
		source := readNeighborOverrideSource(t, "testdata/deferred_finalizer_savepoint", class+".cls")
		writeNeighborOverrideClass(t, root, class, api, source)
		replayExecFinalizer(t, root, api, class+".submit();", `
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='Glade finalizer savepoint body']);
		AsyncApexJob job = [SELECT Status, NumberOfErrors, ExtendedStatus FROM AsyncApexJob WHERE JobType='Queueable'];
		System.assertEquals('Failed', job.Status);
		System.assertEquals(0, job.NumberOfErrors);
		System.assertEquals('Not Serializable: System.Savepoint', job.ExtendedStatus);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
	`)
	})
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
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='Delayed batch marker']);
    `)
	requireSavedSchedule(t, root, db)
	requireExecFutureProbe(t, root, db, `
		System.assertEquals('Observed batch rows: 0', [SELECT Name FROM Account WHERE Name LIKE 'Observed batch rows:%'].Name);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='Delayed batch marker']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex' AND Status='Completed']);
		System.assertEquals(2, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Completed']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Future' AND Status='Completed']);
	`)
}
