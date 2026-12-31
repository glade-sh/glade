package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// delayedLogProject holds one job of each delayed kind. Each writes a mark.
func delayedLogProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	class := func(name, body string) {
		writeSource(t, root, "classes/"+name+".cls", body)
		writeSource(t, root, "classes/"+name+".cls-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	}
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	class("DlyQueue", `public class DlyQueue implements Queueable { public void execute(QueueableContext c) { System.attachFinalizer(new DlyFinal()); System.debug('mark-queueable'); } }`)
	class("DlyFinal", `public class DlyFinal implements Finalizer { public void execute(FinalizerContext c) { System.debug('mark-finalizer'); } }`)
	class("DlyFuture", `public class DlyFuture { @future public static void run() { System.debug('mark-future'); } }`)
	class("DlyBatch", `public class DlyBatch implements Database.Batchable<SObject> {
		public Database.QueryLocator start(Database.BatchableContext c) { System.debug('mark-start'); return Database.getQueryLocator('SELECT Id FROM Account'); }
		public void execute(Database.BatchableContext c, List<SObject> s) { System.debug('mark-execute'); }
		public void finish(Database.BatchableContext c) { System.debug('mark-finish'); } }`)
	writeSource(t, root, "objects/Dly__e/Dly__e.object-meta.xml", `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><eventType>HighVolume</eventType><label>Dly</label><pluralLabel>Dlys</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`)
	writeSource(t, root, "triggers/DlyTrig.trigger", `trigger DlyTrig on Dly__e (after insert) { System.debug('mark-event'); }`)
	writeSource(t, root, "triggers/DlyTrig.trigger-meta.xml", `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`)
	return root
}

func writeSource(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, "force-app", "main", "default", filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// What delayed work writes is in a log of its job's own beside the caller's,
// whatever kind of work it is and whether it is alone, and in the trace.
// NATIVE job_logs internal/server/testdata/soap_job_logs/org.tsv anonymous 62.0,68.0
func TestRunExecDelayedWorkIsLogged(t *testing.T) {
	root := delayedLogProject(t)
	for name, c := range map[string]struct {
		body  string
		marks []string
	}{
		"future":    {`DlyFuture.run();`, []string{"mark-future"}},
		"queueable": {`System.enqueueJob(new DlyQueue());`, []string{"mark-queueable", "mark-finalizer"}},
		"batch":     {`insert new Account(Name='a'); Database.executeBatch(new DlyBatch());`, []string{"mark-start", "mark-execute", "mark-finish"}},
		"event":     {`EventBus.publish(new Dly__e());`, []string{"mark-event"}},
		"mixed":     {`DlyFuture.run(); System.enqueueJob(new DlyQueue()); EventBus.publish(new Dly__e());`, []string{"mark-future", "mark-queueable", "mark-finalizer", "mark-event"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			logPath, tracePath := filepath.Join(dir, "apex.log"), filepath.Join(dir, "trace.json")
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"exec", "--project", root, "--debug-log", logPath, "--trace", tracePath, c.body}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code %d; stderr=%q", code, stderr.String())
			}
			paths, err := filepath.Glob(filepath.Join(dir, "apex*.log"))
			if err != nil {
				t.Fatal(err)
			}
			logs := map[string]string{}
			for _, path := range paths {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				logs[path] = string(data)
			}
			for _, mark := range c.marks {
				line := "|DEBUG|" + mark + "\n"
				count := 0
				for _, log := range logs {
					count += strings.Count(log, line)
				}
				if count != 1 || strings.Contains(logs[logPath], line) {
					t.Errorf("%s: %d lines in all; logs %v", mark, count, logs)
				}
			}
			if name == "queueable" {
				for _, log := range logs {
					if strings.Contains(log, "mark-queueable") && strings.Contains(log, "mark-finalizer") {
						t.Errorf("the Finalizer shares the Queueable's log:\n%s", log)
					}
				}
			}
			// A future's log has a limit block; a Queueable's and a
			// Finalizer's have none.
			for path, log := range logs {
				limits := strings.Contains(log, "|CUMULATIVE_LIMIT_USAGE_END")
				if strings.Contains(log, "mark-future") && !limits ||
					path != logPath && (strings.Contains(log, "mark-queueable") || strings.Contains(log, "mark-finalizer")) && limits {
					t.Errorf("limit block %v:\n%s", limits, log)
				}
			}
			data, err := os.ReadFile(tracePath)
			if err != nil || !strings.Contains(string(data), "apex.") {
				t.Errorf("trace: %v, %d bytes", err, len(data))
			}
		})
	}
}

// A log that lacks lines says so in a line of Glade's, still ends with its
// limits, and --trace-limit brings the lines back.
func TestRunExecDebugLogSaysWhatTheTraceDropped(t *testing.T) {
	body := `Integer n = 0; for (Integer i = 0; i < 40; i++) { n++; } List<Account> a = [SELECT Id FROM Account];`
	for limit, dropped := range map[string]bool{"20": true, "1000": false} {
		logPath := filepath.Join(t.TempDir(), "apex.log")
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"exec", "--project", delayedLogProject(t), "--trace-limit", limit, "--debug-log", logPath, body}, &stdout, &stderr); code != 0 {
			t.Fatalf("exit code %d; stderr=%q", code, stderr.String())
		}
		data, err := os.ReadFile(logPath)
		if err != nil {
			t.Fatal(err)
		}
		log := string(data)
		if strings.Contains(log, "|GLADE_TRACE_TRUNCATED|*** Glade, not Salesforce: ") != dropped || strings.Contains(log, "|SOQL_EXECUTE_BEGIN|") == dropped || !strings.Contains(log, "|CUMULATIVE_LIMIT_USAGE_END") {
			t.Errorf("--trace-limit %s:\n%s", limit, log)
		}
	}
}

// A job log takes no name that a file or the trace already has.
func TestRunExecJobLogOverwritesNothing(t *testing.T) {
	root := delayedLogProject(t)
	dir := t.TempDir()
	logPath, tracePath := filepath.Join(dir, "run.log"), filepath.Join(dir, "run.job-1.log")
	kept := filepath.Join(dir, "run.job-1-2.log")
	if err := os.WriteFile(kept, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"exec", "--project", root, "--debug-log", logPath, "--trace", tracePath, "DlyFuture.run();"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d; stderr=%q", code, stderr.String())
	}
	for path, want := range map[string]string{kept: "mine", tracePath: "traceEvents", filepath.Join(dir, "run.job-1-3.log"): "|DEBUG|mark-future"} {
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), want) {
			t.Errorf("%s: %v %.200s", path, err, data)
		}
	}
	// A trace path through a linked folder names the same file.
	linked := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(dir, linked); err != nil {
		t.Skip(err)
	}
	logPath, tracePath = filepath.Join(dir, "linked.log"), filepath.Join(linked, "linked.job-1.log")
	if code := Run(context.Background(), []string{"exec", "--project", root, "--debug-log", logPath, "--trace", tracePath, "DlyFuture.run();"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d; stderr=%q", code, stderr.String())
	}
	for path, want := range map[string]string{tracePath: "traceEvents", filepath.Join(dir, "linked.job-1-2.log"): "|DEBUG|mark-future"} {
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), want) {
			t.Errorf("%s: %v %.200s", path, err, data)
		}
	}
}

// The jobs that an event subscriber of a future saved on its own are in logs
// too, though they run after the caller's log is written.
func TestRunExecSubscriberJobsAreLogged(t *testing.T) {
	root := subscriberSaveProject(t, subscriberWithChild)
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"exec", "--project", root, "--db", filepath.Join(dir, "org.sqlite"), "--debug-log", filepath.Join(dir, "run.log"), "Publisher.later();"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d; stderr=%q", code, stderr.String())
	}
	paths, err := filepath.Glob(filepath.Join(dir, "run.job-*.log"))
	if err != nil {
		t.Fatal(err)
	}
	var units []string
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, after, _ := strings.Cut(string(data), "|CODE_UNIT_STARTED|[EXTERNAL]|")
		unit, _, _ := strings.Cut(after, "\n")
		units = append(units, unit)
	}
	if !slices.ContainsFunc(units, func(unit string) bool { return strings.Contains(unit, "Worker") }) {
		t.Errorf("no log of the subscriber's Queueable: %q", units)
	}
}
