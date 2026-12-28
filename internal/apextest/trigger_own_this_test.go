package apextest

import (
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE numberChanges trigger_qualified_operands/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestTriggerWritesItsVariableThroughThis(t *testing.T) {
	const trigger = `trigger OwnThis on Account (before insert) {
        Integer count = 1;
        this.count += 2;
        if (count > 0) { this . count++; }
        for (Account a : Trigger.new) { a.Description = String.valueOf(this.count) + count; }
    }`
	inBothTiers(t, func(t *testing.T) {
		for name, body := range map[string]string{
			"qualified": trigger,
			"plain":     strings.NewReplacer("this.", "", "this . ", "").Replace(trigger),
		} {
			t.Run(name, func(t *testing.T) {
				root := t.TempDir()
				writeTriggerMethodsSource(t, root, "OwnThis.trigger", body, "62.0")
				writeTriggerMethodsSource(t, root, "OwnThisTest.cls", `@IsTest private class OwnThisTest {
                    @IsTest static void writes() {
                        Account a = new Account(Name = 'n');
                        insert a;
                        System.assertEquals('44', [SELECT Description FROM Account WHERE Id = :a.Id].Description);
                    }
                }`, "62.0")
				if name == "plain" {
					checkSingleMethodRun(t, root)
					return
				}
				checkTriggerPlatformFault(t, root, "-866477885")
			})
		}
	})
}

var triggerIncident = regexp.MustCompile(`^Fail Internal Salesforce Error: [0-9]+-[0-9]+ `)

func checkTriggerPlatformFault(t *testing.T, root, code string) {
	t.Helper()
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); analysis.HasErrors() {
		t.Fatalf("analysis: %+v", analysis.Diagnostics)
	}
	run := Run(index, Options{NoDiskCache: true})
	if len(run.ExcludedClasses) != 0 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("%+v", run)
	}
	problem := run.Suites[0].Cases[0].Problem
	if problem == nil {
		t.Fatal("insert passed, want internal error " + code)
	}
	got := triggerIncident.ReplaceAllString("Fail "+problem.ResultMessage(), "Fail Internal Salesforce Error: <id> ")
	if want := "Fail Internal Salesforce Error: <id> (" + code + ") (" + code + ")"; problem.Type != "" || got != want {
		t.Fatalf("got %q %q, want %q", problem.Type, got, want)
	}
}
