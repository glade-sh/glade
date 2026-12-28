package apextest

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Preserve both the constructed exception and the caught fault through stopTest.
func TestOrdinaryExceptionStacks(t *testing.T) {
	root := t.TempDir()
	writeTriggerMethodsSource(t, root, "StackSource.cls", `public class StackSource implements Queueable, Database.Batchable<Integer> {
    public static String initial = new IllegalArgumentException().getStackTraceString();
    public class Child {
        public String stack() { return new IllegalArgumentException().getStackTraceString(); }
    }
    public void execute(QueueableContext c) {
        report();
    }
    public Iterable<Integer> start(Database.BatchableContext c) { return new List<Integer>{1}; }
    public void execute(Database.BatchableContext c, List<Integer> chunk) {
        report();
    }
    public void finish(Database.BatchableContext c) {}
    @future public static void later() {
        report();
    }
    public static void report() {
        String made = new IllegalArgumentException().getStackTraceString();
        try { Integer zero = 0; Integer quotient = 1 / zero; }
        catch (Exception e) { System.assert(false, made + '|' + e.getStackTraceString()); }
    }
}`, "68.0")
	writeTriggerMethodsSource(t, root, "StackCheck.cls", `@IsTest private class StackCheck {
    @IsTest static void queue() {
        Test.startTest(); System.enqueueJob(new StackSource());
        Test.stopTest();
    }
    @IsTest static void batchJob() {
        Test.startTest(); Database.executeBatch(new StackSource());
        Test.stopTest();
    }
    @IsTest static void futureJob() {
        Test.startTest(); StackSource.later();
        Test.stopTest();
    }
    @IsTest static void init() {
        System.assert(false, StackSource.initial);
    }
    @IsTest static void inner() {
        System.assert(false, new StackSource.Child().stack());
    }
}`, "68.0")
	index := loadTestIndex(t, root)
	job := func(entry string) string {
		return "Class.StackSource.report: line 18, column 1\n" + entry +
			"|Class.StackSource.report: line 19, column 1\n" + entry
	}
	want := map[string]string{
		"queue":     job("Class.StackSource.execute: line 7, column 1\nClass.StackCheck.queue: line 4, column 1"),
		"batchJob":  job("Class.StackSource.execute: line 11, column 1\nClass.StackCheck.batchJob: line 8, column 1"),
		"futureJob": job("Class.StackSource.later: line 15, column 1\nClass.StackCheck.futureJob: line 12, column 1"),
		"init":      "Class.StackSource.<static_field_init>.initial: line 1, column 1\nClass.StackCheck.init: line 15, column 1",
		"inner":     "Class.StackSource.Child.stack: line 4, column 1\nClass.StackCheck.inner: line 18, column 1",
	}
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprint(bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 5 || len(run.ExcludedClasses) != 0 {
				t.Fatalf("%+v %+v %+v", run.Summary(), run.ExcludedClasses, run.NotRun)
			}
			seen := map[string]bool{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					expected, ok := want[c.MethodName]
					if !ok || seen[c.MethodName] || c.Problem == nil {
						t.Fatal(c.MethodName)
					}
					seen[c.MethodName] = true
					if got := c.Problem.Message; got != "Assertion Failed: "+expected {
						t.Errorf("%s: got %q, want %q", c.MethodName, got, expected)
					}
				}
			}
			if len(seen) != len(want) {
				t.Fatal(seen)
			}
		})
	}
}
