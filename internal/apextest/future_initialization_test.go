package apextest

import (
	"slices"
	"testing"
)

// NATIVE static-superclass-order/org.tsv, StoFormsTest.jobFuture.
// Job submission alone does not run the worker's static initializer.
func TestFutureInitializesAtExecution(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"JobNotes": `public class JobNotes {
	public static List<String> notes = new List<String>();
}`,
		"Worker": `public class Worker {
	static { JobNotes.notes.add('init'); }
	@future public static void later() { JobNotes.notes.add('async'); }
	public static void now() { JobNotes.notes.add('sync'); }
}`,
		"JobChecks": `@IsTest private class JobChecks {
	@IsTest static void submit() {
		Test.startTest();
		Worker.later();
		JobNotes.notes.add('sent');
		Test.stopTest();
		System.debug(String.join(JobNotes.notes, ','));
	}
	@IsTest static void direct() {
		Worker.now();
		System.debug(String.join(JobNotes.notes, ','));
	}
}`,
	})
	for tier, got := range map[string]map[string][]string{"interpreted": interpreted, "bound": bound} {
		for name, want := range map[string]string{"submit": "sent,init,async", "direct": "init,sync"} {
			if !slices.Equal(got[name], []string{want}) {
				t.Errorf("%s %s: got %q, want %q", tier, name, got[name], want)
			}
		}
	}
}
