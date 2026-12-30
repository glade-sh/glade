package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestExecCommittedAsyncNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g10/committed_anonymous/r3g6"
	read := func(t *testing.T, name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	type callback struct {
		probe, phase, cap string
	}
	callbacks := map[string][]callback{}
	probes, err := filepath.Glob(filepath.Join(fixture, "R3G6-*", "org.tsv"))
	if err != nil || len(probes) == 0 {
		t.Fatalf("find native callback rows: %v", err)
	}
	for _, path := range probes {
		probe := filepath.Base(filepath.Dir(path))
		reader := csv.NewReader(strings.NewReader(read(t, filepath.Join(probe, "org.tsv"))))
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) < 2 || !slices.Equal(rows[0], []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"}) {
			t.Fatalf("invalid native callback table %s", path)
		}
		for _, row := range rows[1:] {
			phase, ok := strings.CutPrefix(row[0], probe+"-")
			if !ok || row[2] != "callback" || row[3] != "true" || row[4] != "true" || row[6] != row[1] {
				t.Fatalf("invalid native callback row: %v", row)
			}
			callbacks[row[1]] = append(callbacks[row[1]], callback{probe: probe, phase: phase, cap: row[5]})
		}
	}
	apis := make([]string, 0, len(callbacks))
	for api := range callbacks {
		apis = append(apis, api)
	}
	slices.Sort(apis)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			version := strings.TrimSuffix(api, ".0")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			for _, name := range []string{"LarchBatch", "LarchQueue"} {
				path := filepath.Join(root, "force-app/main/default/classes", name+version+".cls")
				writeTestFile(t, path, strings.ReplaceAll(read(t, name+".cls"), name, name+version))
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}

			db := filepath.Join(root, "state.sqlite")
			run := func(source string) []string {
				t.Helper()
				var stdout bytes.Buffer
				err := runExec(context.Background(), []string{"--project", root, "--db", db, "--limit-mode", "strict", "--json", source}, &stdout)
				if err != nil {
					t.Fatal(err)
				}
				var result struct{ Debug []string }
				decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &result)
				return result.Debug
			}
			submit := strings.ReplaceAll(read(t, "submit.apex"), "VERSION", version)
			for _, statement := range strings.Split(strings.TrimSpace(submit), "\n") {
				// Salesforce captured each submission in its own transaction.
				if !strings.HasPrefix(statement, "System.debug") {
					run(statement)
				}
			}
			debug := run(read(t, "read.apex"))
			if len(debug) != 1 || !strings.HasPrefix(debug[0], "G6|") {
				t.Fatalf("unexpected readback: %v", debug)
			}
			var observations map[string]string
			if err := json.Unmarshal([]byte(strings.TrimPrefix(debug[0], "G6|")), &observations); err != nil {
				t.Fatal(err)
			}
			for _, tc := range callbacks[api] {
				t.Run(tc.probe+"/"+tc.phase, func(t *testing.T) {
					label := tc.phase
					if label == "queue-execute" {
						label = "queue"
					}
					got, ok := observations["Larch-"+version+"-"+label]
					if !ok {
						t.Fatalf("no callback row, native callout cap %s", tc.cap)
					}
					if got != tc.cap {
						t.Errorf("callout cap = %s, native %s", got, tc.cap)
					}
				})
			}
		})
	}
}

func TestExecCommittedDMLSurvivesQueueableFailure(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/ReviewQueue.cls")
	writeTestFile(t, class, `public class ReviewQueue implements Queueable, Finalizer {
		public void execute(QueueableContext c) {
			System.attachFinalizer(this);
			insert new Account(Name='Review child');
			System.assert(false,'Review queue failure');
		}
		public void execute(FinalizerContext c) {
			System.assertEquals('UNHANDLED_EXCEPTION', String.valueOf(c.getResult()));
			System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Review child']);
			insert new Account(Name='Review finalizer');
		}
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")

	db := filepath.Join(root, "state.sqlite")
	run := func(source string) error {
		return runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{})
	}
	err := run("insert new Account(Name='Review parent'); System.enqueueJob(new ReviewQueue());")
	if err == nil || !strings.Contains(err.Error(), "Review queue failure") {
		t.Fatalf("expected Queueable assertion failure, got %v", err)
	}
	if err := run(`
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Review parent']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Review child']);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Review finalizer']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Failed']);
	`); err != nil {
		t.Fatalf("unexpected SQLite state on reopen: %v", err)
	}
}

func TestExecCommittedCallbackFailureDoesNotStrandSibling(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/SiblingQueue.cls")
	writeTestFile(t, class, `public class SiblingQueue implements Queueable {
		private Boolean fail;
		public SiblingQueue(Boolean fail) { this.fail = fail; }
		public class Timer implements Schedulable {
			private Boolean fail;
			public Timer(Boolean fail) { this.fail = fail; }
			public void execute(SchedulableContext c) { new SiblingQueue(fail).run(); }
		}
		public void execute(QueueableContext c) { run(); }
		private void run() {
			insert new Account(Name=fail ? 'Failed callback' : 'Sibling callback');
			if (fail) {
				System.enqueueJob(new SiblingQueue(false));
				System.assert(false, 'First callback failed');
			}
		}
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")

	for _, tc := range []struct{ kind, submit string }{
		{"Queueable", "System.enqueueJob(new SiblingQueue(true));"},
		{"ScheduledApex", "System.schedule('Failing schedule', '0 0 0 * * ?', new SiblingQueue.Timer(true));"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			db := filepath.Join(t.TempDir(), "state.sqlite")
			run := func(source string) error {
				return runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{})
			}
			err := run(tc.submit + " System.enqueueJob(new SiblingQueue(false));")
			if tc.kind == "ScheduledApex" {
				if err != nil {
					t.Fatal(err)
				}
				if err := run(`
                    System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Sibling callback']);
                    System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='ScheduledApex' AND Status='Queued']);
                `); err != nil {
					t.Fatal(err)
				}
				requireSavedSchedule(t, root, db)
				if err := run(`
                    AsyncApexJob failed = [SELECT ExtendedStatus FROM AsyncApexJob WHERE JobType='ScheduledApex'];
                    System.assert(failed.ExtendedStatus.contains('First callback failed'), failed.ExtendedStatus);
                `); err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "First callback failed") {
				t.Fatalf("expected first callback failure, got %v", err)
			}
			if err := run(fmt.Sprintf(`
		System.assertEquals(0, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Queued']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = '%s' AND Status = 'Failed']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Completed']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Failed callback']);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Sibling callback']);
	`, tc.kind)); err != nil {
				t.Fatalf("unexpected SQLite state on reopen: %v", err)
			}
		})
	}
}

func TestExecCommittedAsyncSurvivesDebugLogWriteFailure(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/WriteQueue.cls")
	writeTestFile(t, class, `public class WriteQueue implements Queueable {
		public void execute(QueueableContext c) {
			insert new Account(Name='Review callback');
		}
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")

	db := filepath.Join(root, "state.sqlite")
	logDir := t.TempDir()
	err := runExec(context.Background(), []string{"--project", root, "--db", db, "--debug-log", logDir,
		"insert new Account(Name='Review parent'); System.enqueueJob(new WriteQueue());"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), logDir) {
		t.Fatalf("expected debug-log write error for %s, got %v", logDir, err)
	}
	err = runExec(context.Background(), []string{"--project", root, "--db", db, "--json", `
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Review parent']);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Review callback']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Completed']);
	`}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("unexpected SQLite state on reopen: %v", err)
	}
}

func TestExecCommittedAsyncSavepointRollback(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/SavepointQueue.cls")
	writeTestFile(t, class, `public class SavepointQueue implements Queueable {
		private String name;
		public SavepointQueue(String name) { this.name = name; }
		public void execute(QueueableContext c) { insert new Account(Name = name); }
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>")
	db := filepath.Join(root, "state.sqlite")
	run := func(source string) {
		t.Helper()
		if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
	}
	run(`
		System.enqueueJob(new SavepointQueue('Before savepoint'));
		Savepoint sp = Database.setSavepoint();
		System.enqueueJob(new SavepointQueue('Rolled back'));
		Database.rollback(sp);
		System.enqueueJob(new SavepointQueue('After rollback'));
	`)
	run(`
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Rolled back']);
		System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name IN ('Before savepoint', 'After rollback')]);
		System.assertEquals(2, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Completed']);
	`)
}

func TestExecCommittedAsyncBoundsImmediateQueueableChain(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/ChainQueue.cls")
	writeTestFile(t, class, `public class ChainQueue implements Queueable {
		private Integer remaining;
		public ChainQueue(Integer remaining) { this.remaining = remaining; }
		public void execute(QueueableContext c) {
			if (remaining > 1) System.enqueueJob(new ChainQueue(remaining - 1));
		}
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")

	db := filepath.Join(root, "state.sqlite")
	run := func(source string) error {
		t.Helper()
		return runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{})
	}
	err := run("System.enqueueJob(new ChainQueue(101));")
	if err == nil || !strings.Contains(err.Error(), "anonymous async drain stopped after 100 callbacks") {
		t.Fatalf("expected synchronous drain to stop at its callback limit, got %v", err)
	}
	if err := run(`
		System.assertEquals(100, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Completed']);
		System.assertEquals(0, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Queued']);
		AsyncApexJob overflow = [SELECT Status, ExtendedStatus, NumberOfErrors FROM AsyncApexJob WHERE JobType = 'Queueable' AND Status = 'Failed'];
		System.assert(overflow.ExtendedStatus.contains('anonymous async drain stopped after 100 callbacks'));
		System.assertEquals(1, overflow.NumberOfErrors);
	`); err != nil {
		t.Fatalf("unexpected SQLite state on reopen: %v", err)
	}
}

func TestExecCommittedBatchFinishFailureKeepsExecuteWrites(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/FinishFailureBatch.cls")
	writeTestFile(t, class, `public class FinishFailureBatch implements Database.Batchable<SObject> {
		public Database.QueryLocator start(Database.BatchableContext c) {
			return Database.getQueryLocator([SELECT Id FROM Account WHERE Name = 'Batch scope']);
		}
		public void execute(Database.BatchableContext c, List<SObject> rows) {
			insert new Account(Name='Batch execute');
			System.enqueueJob(new Marker('Execute child'));
		}
		public void finish(Database.BatchableContext c) {
			insert new Account(Name='Batch finish');
			System.enqueueJob(new Marker('Finish child'));
			System.assert(false, 'Batch finish failed');
		}
		public class Marker implements Queueable {
			private String name;
			public Marker(String name) { this.name = name; }
			public void execute(QueueableContext c) { insert new Account(Name=name); }
		}
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")

	for _, tc := range []struct{ name, submit string }{
		{"direct", "Database.executeBatch(new FinishFailureBatch(), 1);"},
		{"scheduled", "System.scheduleBatch(new FinishFailureBatch(), 'Due now', 0, 1);"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := filepath.Join(t.TempDir(), "state.sqlite")
			run := func(source string) error {
				return runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{})
			}
			submitErr := run("insert new Account(Name='Batch scope'); " + tc.submit)
			if err := run(`
		AsyncApexJob job = [SELECT Status, ExtendedStatus, JobItemsProcessed, NumberOfErrors
			FROM AsyncApexJob WHERE JobType = 'BatchApex'];
		System.assertEquals('Completed', job.Status);
		System.assert(job.ExtendedStatus.contains('Batch finish failed'), job.ExtendedStatus);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Batch execute']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Batch finish']);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Execute child']);
		System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Finish child']);
		System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType = 'Queueable']);
		System.assertEquals(1, job.JobItemsProcessed);
		System.assertEquals(1, job.NumberOfErrors);
	`); err != nil {
				t.Fatalf("unexpected SQLite state on reopen: %v", err)
			}
			if submitErr != nil {
				t.Fatalf("Batch Apex submission failed: %v", submitErr)
			}
		})
	}
}

func TestExecCommittedBatchCalloutWithoutMarkerNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g10/batch_callout_r3g6"
	batch, err := os.ReadFile(filepath.Join(fixture, "ReviewBatch.cls"))
	if err != nil {
		t.Fatal(err)
	}
	table, err := os.Open(filepath.Join(fixture, "anonymous/org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer table.Close()
	reader := csv.NewReader(table)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("expected 19 native API observations, got %d (%v)", len(rows)-1, err)
	}
	for _, row := range rows[1:] {
		api := row[0]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			path := filepath.Join(root, "force-app/main/default/classes/ReviewBatch.cls")
			writeTestFile(t, path, string(batch))
			writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")

			db := filepath.Join(root, "state.sqlite")
			run := func(source string) error {
				return runExec(context.Background(), []string{"--project", root, "--db", db, "--limit-mode", "strict", "--json", source}, &bytes.Buffer{})
			}
			if row[2] != "succeeded" {
				t.Fatalf("unexpected native submission outcome %q", row[2])
			}
			if err := run("Database.executeBatch(new ReviewBatch());"); err != nil {
				t.Fatalf("Batch Apex submission failed: %v", err)
			}
			if err := run(fmt.Sprintf(`
				AsyncApexJob job = [SELECT Status, ExtendedStatus FROM AsyncApexJob WHERE JobType = 'BatchApex'];
				System.assertEquals('%s', job.Status);
				System.assert(job.ExtendedStatus.endsWith('%s'), job.ExtendedStatus);
			`, row[3], row[4])); err != nil {
				t.Fatalf("unexpected persisted Batch Apex failure: %v", err)
			}
		})
	}
}

func TestExecCommittedQueryLocatorFinishFailureKeepsExecuteErrorCount(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/FailingChunks.cls")
	writeTestFile(t, class, `public class FailingChunks implements Database.Batchable<SObject> {
		public Database.QueryLocator start(Database.BatchableContext c) {
			return Database.getQueryLocator([SELECT Id FROM Account WHERE Name = 'Chunk scope']);
		}
		public void execute(Database.BatchableContext c, List<SObject> rows) {
			System.assert(false, 'Chunk failed');
		}
		public void finish(Database.BatchableContext c) {
			System.assert(false, 'Finish failed');
		}
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>")
	db := filepath.Join(root, "state.sqlite")
	run := func(source string) {
		t.Helper()
		if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
	}
	run(`insert new List<Account>{new Account(Name='Chunk scope'), new Account(Name='Chunk scope')};
		Database.executeBatch(new FailingChunks(), 1);`)
	run(`AsyncApexJob job = [SELECT Status, ExtendedStatus, NumberOfErrors FROM AsyncApexJob WHERE JobType = 'BatchApex'];
		System.assertEquals('Failed', job.Status);
		System.assert(job.ExtendedStatus.contains('Finish failed'), job.ExtendedStatus);
		System.assertEquals(2, [SELECT COUNT() FROM AsyncApexJob WHERE ParentJobId = :job.Id AND Status = 'Failed']);
		System.assertEquals(2, job.NumberOfErrors);`)
}
