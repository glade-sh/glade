package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Isolate the trigger with a local Queueable so a rejected declaration
// cannot be mistaken for a job that ran without inserting a record.
// NATIVE trigger-methods/org.tsv:102-105 istest 50.0, 62.0, 67.0, 68.0
func TestTriggerLocalQueueableResult(t *testing.T) {
	var kind, answer string
	for _, row := range triggerMethodsTable(t, "gaps.tsv") {
		if row[0] == "clsQueue" {
			kind, answer = row[1], row[2]
		}
	}
	checked := 0
	for _, row := range triggerMethodsTable(t, "org.tsv") {
		if row[0] != "clsQueue" {
			continue
		}
		checked++
		t.Run(row[1], func(t *testing.T) {
			root := t.TempDir()
			for _, name := range []string{"TmdClsQueue.trigger", "TmdTest.cls"} {
				raw, err := os.ReadFile(filepath.Join(triggerMethodsEvidence, "run", name))
				if err != nil {
					t.Fatal(err)
				}
				writeTriggerMethodsSource(t, root, name, string(raw), row[1])
			}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Filter: "TmdTest.clsQueue"})
			for _, bad := range run.ExcludedClasses {
				if kind == "refused" && filepath.Base(bad.File) == "TmdClsQueue.trigger" {
					if bad.Message != "Invalid type: Job" {
						t.Fatalf("unexpected trigger refusal: %s", bad.Message)
					}
					return
				}
			}
			for _, suite := range run.Suites {
				for _, out := range suite.Cases {
					if out.MethodName != "clsQueue" || out.Problem == nil {
						continue
					}
					got := out.Problem.Message
					if kind == "result" && got == answer && !strings.HasSuffix(got, row[3]) || kind == "" && strings.HasSuffix(got, row[3]) {
						return
					}
					t.Fatalf("trigger result %q, native %q, listed %s %q", got, row[3], kind, answer)
				}
			}
			t.Fatal("missing trigger outcome")
		})
	}
	if checked != len(triggerMethodsAPIs) {
		t.Fatalf("checked %d trigger rows, want %d", checked, len(triggerMethodsAPIs))
	}
}
