package apextest

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// A prefix statement has the same target inside and outside a method.
// NATIVE plainPrefix testdata/conformance/increment_of_a_list_element/org.tsv:266-269
// NATIVE class_calls_method, outer_var testdata/conformance/anonymous_local_methods_c4/org.tsv
func TestPrefixInAnonymousMethod(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		for name, source := range map[string]string{
			"outer":            "List<Integer> xs = new List<Integer>{1}; ++xs[0]; System.assertEquals(2, xs[0]);",
			"parameter":        "void bump(List<Integer> xs) { ++xs[0]; } List<Integer> vals = new List<Integer>{1}; bump(vals); System.assertEquals(2, vals[0]);",
			"outer variable":   "List<Long> xs = new List<Long>{1L}; void bump() { --xs[0]; } bump(); System.assertEquals(0L, xs[0]);",
			"grouped later":    "List<Integer> unused, xs = new List<Integer>{1}; void bump() { ++xs[0]; } bump(); System.assertEquals(2, xs[0]);",
			"grouped first":    "List<Long> ns = new List<Long>{2L}, other; void down() { --ns[0]; } down(); System.assertEquals(1L, ns[0]);",
			"grouped middle":   "List<Integer> a, b = new List<Integer>{0}, c; void bump() { ++b[0]; } void relay() { bump(); } relay(); System.assertEquals(1, b[0]);",
			"plain outer read": "List<Integer> a, b = new List<Integer>{3}; Integer read() { return b[0]; } System.assertEquals(3, read());",
			"separate offsets": "/* é */ void up(List<Integer> xs) { ++xs[0]; } void down(List<Integer> xs) { --xs[0]; } List<Integer> xs = new List<Integer>{1}; ++xs[0]; up(xs); down(xs); System.assertEquals(2, xs[0]);",
			"nested":           "void bump(List<List<Integer>> xs) { if (true) { ++xs[0][0]; } } List<List<Integer>> grid = new List<List<Integer>>{new List<Integer>{1}}; bump(grid); System.assertEquals(2, grid[0][0]);",
			"transient class":  "class Counter { void bump(List<Integer> xs) { ++xs[0]; } } List<Integer> xs = new List<Integer>{1}; new Counter().bump(xs); System.assertEquals(2, xs[0]);",
			"relay":            "void bump(List<Integer> xs) { ++xs[0]; } class Relay { void callIt(List<Integer> xs) { bump(xs); } } List<Integer> xs = new List<Integer>{1}; new Relay().callIt(xs); System.assertEquals(2, xs[0]);",
		} {
			t.Run(name, func(t *testing.T) {
				prepared, err := PrepareAnonymousSource(source, typesys.Index{}, "68.0")
				if err != nil {
					t.Fatal(err)
				}
				defer prepared.Close()
				body := prepared.Body
				if result := sema.AnalyzeAnonymous(prepared.Index, body, prepared.APIVersion); result.HasErrors() {
					t.Fatalf("analysis: %+v", result.Diagnostics)
				}
				approved := sema.ApprovedAnonymousPrefixStatements(prepared.Index, body, prepared.APIVersion)
				for i := range body {
					if (strings.HasPrefix(body[i:], "++") || strings.HasPrefix(body[i:], "--")) && !approved[i] {
						t.Errorf("missing approval at byte %d: %v", i, approved)
					}
				}
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: prepared.APIVersion, ApprovedPrefixStatements: approved})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				if err := prepared.RegisterRuntime(machine); err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	})
}

func TestPrefixInSavedAndTriggerMethods(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		root := t.TempDir()
		writeTriggerMethodsSource(t, root, "Bump.trigger", `trigger Bump on Account (before insert) {
			static void bump(List<Integer> xs) { ++xs[0]; }
			List<Integer> counts = new List<Integer>{0};
			bump(counts);
			for (Account a : Trigger.new) a.NumberOfEmployees = counts[0];
		}`, "62.0")
		writeTriggerMethodsSource(t, root, "BumpTest.cls", `@IsTest private class BumpTest {
			private class Counter { void bump(List<Integer> xs) { ++xs[0]; } }
			@IsTest static void runIt() {
				List<Integer> xs = new List<Integer>{0};
				new Counter().bump(xs);
				System.assertEquals(1, xs[0]);
				Account a = new Account(Name = 'n');
				insert a;
				System.assertEquals(1, [SELECT NumberOfEmployees FROM Account WHERE Id = :a.Id].NumberOfEmployees);
			}
		}`, "62.0")
		checkSingleMethodRun(t, root)
	})
}

func checkSingleMethodRun(t *testing.T, root string) {
	t.Helper()
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); analysis.HasErrors() {
		t.Fatalf("analysis: %+v", analysis.Diagnostics)
	}
	run := Run(index, Options{NoDiskCache: true})
	if len(run.ExcludedClasses) != 0 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
		t.Fatalf("%+v", run)
	}
}
