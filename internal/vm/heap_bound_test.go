package vm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The heap bound lets the strict statement check skip the exact measurement
// while a running upper bound is at or under the cap. These tests hold it to
// two rules. In verify mode the bound is never below the exact total. In fast
// mode nothing a program can observe moves: outcomes, the statement a heap
// LimitException lands on, its message, and the reported heap size.

// heapBoundVerifyVariants are the verify settings every shape runs under.
// untrack drops the account after each statement, so writes take the paths
// they take in fast mode. every sets the bound to the exact figure on a fixed
// period, so a write is checked against a bound of every age. With 1 it is
// exact before each statement, and growth nobody reports always shows.
var heapBoundVerifyVariants = []struct {
	name    string
	untrack bool
	every   int
}{
	{"plain", false, 0},
	{"untrack", true, 0},
	{"untrack-every-1", true, 1},
	{"untrack-every-5", true, 5},
	{"every-3", false, 3},
}

// heapBoundProjectRun runs the project's test classes and lists every test
// method with its status and message.
func heapBoundProjectRun(index typesys.Index, classes ...string) []string {
	return heapBoundOutcomes(apextest.Run(index, apextest.Options{NoDiskCache: true, SelectedClasses: classes}))
}

// These methods fail by design, with the bound on or off. Those that read the
// heap report the figure in their assertion message, one grows a String past its length limit,
// and HeapThrowTest passes the native heap limit.
var heapBoundFailingMethods = map[string]bool{
	"HeapEdgeTest.probeFigure": true, "HeapEdgeTest.stringDouble": true,
	"HeapThrowTest.inTheTestMethod": true, "HeapThrowTest.inAHelper": true,
	"HeapThrowTest.inATemporaryString": true, "HeapThrowTest.insideTry": true,
	"HeapReadingsTest.updateEachRecord": true, "HeapReadingsTest.readEachRecord": true,
	"HeapReadingsTest.mapBesideRecords": true, "HeapReadingsTest.growRecords": true,
	"HeapReadingsTest.readInHelper": true,
	"HeapWindowTest.queueable":      true, "HeapWindowTest.future": true,
	"HeapWindowTest.failingJob": true, "HeapWindowTest.subscriber": true,
	"HeapKeptReadingsTest.fieldMapsHeld": true, "HeapKeptReadingsTest.fieldMapCopies": true,
	"HeapKeptReadingsTest.fieldMapWritten": true, "HeapKeptReadingsTest.fieldMapsUnderOtherRights": true,
	"HeapKeptReadingsTest.globalDescribe": true, "HeapKeptReadingsTest.describeResults": true,
	"HeapKeptReadingsTest.picklists": true, "HeapKeptReadingsTest.recordsChanged": true,
	"HeapKeptReadingsTest.recordsQueried": true, "HeapKeptReadingsTest.rolledBack": true,
}

// heapBoundBaseline runs the project with the bound off and every strict heap
// check compared with a full walk.
func heapBoundBaseline(t *testing.T, index typesys.Index, classes ...string) []string {
	t.Helper()
	defer vm.SetHeapBoundForTest("", false, 0)()
	defer vm.SetHeapFullWalkVerification(true, false)()
	want := heapBoundProjectRun(index, classes...)
	for _, line := range want {
		name, outcome, _ := strings.Cut(line, " ")
		if passed := strings.HasPrefix(outcome, string(testreport.StatusPass)); passed == heapBoundFailingMethods[name] {
			t.Errorf("with the bound off: %s", line)
		}
	}
	return want
}

// heapBoundOutcomes lists every test method with its status and message.
func heapBoundOutcomes(report testreport.Run) []string {
	var out []string
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			line := c.ClassName + "." + c.MethodName + " " + string(c.Status)
			if c.Problem != nil {
				line += " " + c.Problem.Message
			}
			out = append(out, line)
		}
	}
	sort.Strings(out)
	return out
}

func heapBoundPrograms(t *testing.T) map[string]string {
	t.Helper()
	return heapBoundProgramsIn(t, "exec")
}

func heapBoundProgramsIn(t *testing.T, folder string) map[string]string {
	t.Helper()
	paths, err := filepath.Glob("testdata/heap_bound/" + folder + "/*.apex")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no programs: %v", err)
	}
	programs := make(map[string]string, len(paths))
	for _, path := range paths {
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		programs[strings.TrimSuffix(filepath.Base(path), ".apex")] = string(text)
	}
	return programs
}

// heapBoundRun executes source in strict mode and returns what a program can
// observe of the run. Tracing is off, as in a test run: the bound stays idle
// while a trace is recorded.
func heapBoundRun(t *testing.T, fixture *heapReceiverFixture, source string, cap int) string {
	t.Helper()
	machine := vm.New(nil)
	machine.SetTraceEnabled(false)
	org := fixture.org.CloneRuntimeForApexTest()
	machine.SetOrg(&org)
	if err := apextest.RegisterProjectRuntime(machine, fixture.index); err != nil {
		t.Fatal(err)
	}
	machine.SetLimitMode(vm.LimitModeStrict)
	caps, _ := vm.LimitCapsForProfile("default")
	caps.HeapSize = cap
	machine.SetLimitCaps(caps)
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	text := ""
	if err != nil {
		text = err.Error()
	}
	return fmt.Sprintf("err=%q heap=%d violations=%v", text, result.Limits.HeapSize, result.LimitViolations)
}

func reportHeapBoundViolations(t *testing.T, name string) {
	t.Helper()
	skipped, exact, violations := vm.HeapBoundCountsForTest()
	if skipped == 0 {
		t.Errorf("%s: the bound proved no statement (exact %d), so nothing was compared", name, exact)
	}
	for i, text := range violations {
		if i == 5 {
			t.Errorf("%s: %d more", name, len(violations)-i)
			break
		}
		t.Errorf("%s: %s", name, text)
	}
}

// The project's test classes run once with the bound off, then under every
// verify setting and in fast mode.
func TestHeapBoundInTests(t *testing.T) {
	index := heapBoundIndex(t)
	want := heapBoundBaseline(t, index)
	if len(want) < 80 {
		t.Fatalf("only %d test methods ran", len(want))
	}
	defer vm.SetHeapFullWalkVerification(false, false)()
	for _, variant := range heapBoundVerifyVariants {
		restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
		got := heapBoundProjectRun(index)
		reportHeapBoundViolations(t, variant.name)
		restore()
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: outcomes differ from the run with the bound off:\n%s", variant.name, strings.Join(got, "\n"))
		}
	}
	restore := vm.SetHeapBoundForTest("fast", false, 0)
	got := heapBoundProjectRun(index)
	skipped, _, _ := vm.HeapBoundCountsForTest()
	restore()
	if skipped == 0 {
		t.Error("fast mode skipped no statement check")
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("fast mode outcomes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestHeapBoundNeverBelowExactInPrograms(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	programs := heapBoundPrograms(t)
	for _, variant := range heapBoundVerifyVariants {
		restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
		for _, source := range programs {
			// Run to completion or to the cap; either way every statement on
			// the way is compared.
			heapBoundRun(t, fixture, source, 200000)
		}
		reportHeapBoundViolations(t, variant.name)
		restore()
	}
}

// heapBoundStops lists the programs that end in an error on purpose.
var heapBoundStops = map[string]string{
	"failAfterCallee": "Divide by 0", "probeFigure": "Assertion Failed", "probeThenFail": "Invalid integer",
	"splitJoin": "Too many heapSize", "startStopTest": "only allowed during testing", "stringDouble": "Too many heapSize",
	"throwInCallee": "stopped at 20",
}

// An error stops a program without a word in the tests above, and nothing
// after it is compared. So every program has to reach its end under a cap that
// leaves room, or stop the way it is meant to. The exact check runs alone here
// and has to agree with a full walk at every statement.
func TestHeapBoundProgramsReachTheirEnd(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(true, false)()
	defer vm.SetHeapBoundForTest("", false, 0)()
	fixture := heapBoundFixture(t)
	for name, source := range heapBoundPrograms(t) {
		got := heapBoundRun(t, fixture, source, 5000000)
		stop, stops := heapBoundStops[name]
		if stops && !strings.Contains(got, stop) || !stops && !strings.HasPrefix(got, `err=""`) {
			t.Errorf("%s: %.200s, want %q", name, got, stop)
		}
	}
}

// Each program runs under caps it stays below, caps it crosses early and caps
// it crosses late. The exact check decides every LimitException, so the error
// and the final heap figure are the same with the bound on.
func TestHeapBoundFastMatchesExactAtCaps(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	programs := heapBoundPrograms(t)
	type key struct {
		name string
		unit int
		cap  int
	}
	// HeapHolder.unit scales the strings the programs build.
	caps := map[int][]int{300: {6000, 45000, 200000, 900000}, 3000: {45000, 900000}}
	want := make(map[key]string)
	threw := 0
	restore := vm.SetHeapBoundForTest("", false, 0)
	for name, source := range programs {
		for unit, unitCaps := range caps {
			for _, cap := range unitCaps {
				got := heapBoundRun(t, fixture, fmt.Sprintf("HeapHolder.unit = %d; %s", unit, source), cap)
				want[key{name, unit, cap}] = got
				if strings.Contains(got, "Too many heapSize") {
					threw++
				}
			}
		}
	}
	if threw < len(want)/4 || threw > len(want)*3/4 {
		t.Errorf("%d of %d runs hit the heap cap; the caps no longer straddle the programs", threw, len(want))
	}
	restore()
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	engaged := 0
	var before int64
	for k, exact := range want {
		got := heapBoundRun(t, fixture, fmt.Sprintf("HeapHolder.unit = %d; %s", k.unit, programs[k.name]), k.cap)
		if got != exact {
			t.Errorf("%s unit %d cap %d:\n fast  %s\n exact %s", k.name, k.unit, k.cap, got, exact)
		}
		if skipped, _, _ := vm.HeapBoundCountsForTest(); skipped > before {
			engaged++
			before = skipped
		}
	}
	t.Logf("%d runs, %d hit the heap cap, %d skipped statement checks in fast mode", len(want), threw, engaged)
	if engaged < len(want)*3/4 {
		t.Errorf("fast mode skipped statement checks in only %d of %d runs", engaged, len(want))
	}
}

// The one figure that can differ: the final heap of a run that ends in an
// error, when the failing statement had already changed a collection. The exact
// check left the figure of the statement before. The bound is settled as the
// run ends, so it shows the change. The error itself is the same. Test results
// do not carry this figure; glade exec and the debug log do.
func TestHeapBoundFinalFigureAfterFailingStatement(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	const kept = "List<String> kept = new List<String>(); for (Integer i = 0; i < 12; i++) { kept.add(HeapHolder.big(i)); } "
	run := func(mode, statement string) (string, int) {
		t.Helper()
		defer vm.SetHeapBoundForTest(mode, false, 0)()
		text, rest, ok := strings.Cut(heapBoundRun(t, fixture, kept+statement, 900000), " heap=")
		var heap int
		if _, err := fmt.Sscanf(rest, "%d", &heap); !ok || err != nil {
			t.Fatalf("no heap figure in %q", rest)
		}
		return text, heap
	}
	for _, tc := range []struct {
		statement string
		change    int
	}{
		{"Integer n = kept.size() + Integer.valueOf('x');", 0},
		{"Integer n = OrgLimits.getMap().size() + kept.size() + Integer.valueOf('x');", 0},
		// HeapHolder.big(0) is 301 characters in one slot.
		{"Integer n = kept.remove(0).length() + Integer.valueOf('x');", -305},
	} {
		wantErr, want := run("", tc.statement)
		gotErr, got := run("fast", tc.statement)
		if gotErr != wantErr || !strings.Contains(wantErr, "Invalid integer: x") {
			t.Errorf("%s: fast %s, exact %s", tc.statement, gotErr, wantErr)
		}
		if got != want+tc.change {
			t.Errorf("%s: fast heap %d, exact %d, want a change of %d", tc.statement, got, want, tc.change)
		}
	}
}

// A platform method can grow its receiver without a mutation hook, and a
// receiver reached through an implicit field is not among the values of the
// call's section. Every spelling must end the bound's run.
func TestHeapBoundNativeCallReceiverSpellings(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := newHeapReceiverFixture(t)
	// The earlier statements let the bound start before the native call.
	const warm = "List<String> pad = new List<String>(); for (Integer i = 0; i < 40; i++) { pad.add('p' + i); } "
	spellings := strings.Fields(`implicitStatic qualifiedStatic implicitAlias thisAlias foldedAlias
		classNamedAlias safeAlias headerAlias headerStatic headerGetter responseAlias mailAlias
		generatorAlias recordAlias listAlias setAlias mapAlias boxField thisBoxField boxGetter
		localBoxGetter getter thisGetter autoGetter staticGetter qualifiedGetter inheritedField
		superField inheritedStatic restContext baseShadowed`)
	source := func(name string) string {
		return warm + "HeapReceiver h = new HeapReceiver(); h." + name + "(300000); Integer done = 1; pad.add('q'); pad.add('r');"
	}
	for _, variant := range heapBoundVerifyVariants {
		restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
		for _, name := range spellings {
			if got := heapBoundRun(t, fixture, source(name), 10000000); !strings.HasPrefix(got, `err=""`) {
				t.Errorf("%s %s: %s", variant.name, name, got)
			}
		}
		reportHeapBoundViolations(t, variant.name)
		restore()
	}
	for _, name := range spellings {
		restore := vm.SetHeapBoundForTest("", false, 0)
		exact := heapBoundRun(t, fixture, source(name), 100000)
		restore()
		restore = vm.SetHeapBoundForTest("fast", false, 0)
		got := heapBoundRun(t, fixture, source(name), 100000)
		restore()
		if got != exact || !strings.Contains(got, "Too many heapSize: 30") {
			t.Errorf("%s:\n fast  %s\n exact %s\n want the heap LimitException in both", name, got, exact)
		}
	}
}

// System.runAs on an unsaved User inserts it and writes the new Id into the
// caller's record, outside the mutation hooks. A static can hold that record,
// so the exact check must see the write too.
func TestHeapBoundRunAsUnsavedUser(t *testing.T) {
	index := heapBoundIndex(t)
	want := heapBoundBaseline(t, index, "HeapRunAsTest")
	if len(want) != 5 {
		t.Fatalf("HeapRunAsTest ran %d methods: %v", len(want), want)
	}
	defer vm.SetHeapFullWalkVerification(false, false)()
	for _, variant := range heapBoundVerifyVariants {
		restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
		got := heapBoundProjectRun(index, "HeapRunAsTest")
		reportHeapBoundViolations(t, variant.name)
		restore()
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: outcomes %v, want %v", variant.name, got, want)
		}
	}
}

// A field-level addError reaches the record without callValueMember, so the
// member guard never saw it. The call grows the record, so the bound must
// stop trusting the section, or the heap LimitException lands late.
func TestHeapBoundFieldAddError(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	const warm = "List<String> pad = new List<String>(); for (Integer i = 0; i < 40; i++) { pad.add('p' + i); } "
	programs := map[string]string{
		"local":  warm + "HeapRecordHolder.addErrors(new Account(Name = 'n'));",
		"static": warm + "HeapRecordHolder.addHeldErrors();",
		"alias":  warm + "HeapRecordHolder.addErrors(HeapRecordHolder.held);",
	}
	for name, source := range programs {
		for _, variant := range heapBoundVerifyVariants {
			restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
			heapBoundRun(t, fixture, source, 100000)
			reportHeapBoundViolations(t, name+" "+variant.name)
			restore()
		}
		restore := vm.SetHeapBoundForTest("", false, 0)
		exact := heapBoundRun(t, fixture, source, 100000)
		restore()
		restore = vm.SetHeapBoundForTest("fast", false, 0)
		got := heapBoundRun(t, fixture, source, 100000)
		restore()
		if got != exact {
			t.Errorf("%s:\n fast  %s\n exact %s", name, got, exact)
		}
		if !strings.Contains(exact, "Too many heapSize") {
			t.Errorf("%s: the exact run did not hit the heap cap: %s", name, exact)
		}
	}
}

// A variable named assert is not System.Assert. Its methods can grow what it
// holds, so the bound must not trust them as assertion calls.
func TestHeapBoundAssertNamedVariable(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	const warm = "List<String> pad = new List<String>(); for (Integer i = 0; i < 40; i++) { pad.add('p' + i); } "
	source := warm + "List<String> assert = new List<String>(); for (Integer i = 0; i < 400; i++) { assert.add('x'.repeat(300) + i); }"
	for _, variant := range heapBoundVerifyVariants {
		restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
		heapBoundRun(t, fixture, source, 100000)
		reportHeapBoundViolations(t, variant.name)
		restore()
	}
	restore := vm.SetHeapBoundForTest("", false, 0)
	exact := heapBoundRun(t, fixture, source, 100000)
	restore()
	restore = vm.SetHeapBoundForTest("fast", false, 0)
	got := heapBoundRun(t, fixture, source, 100000)
	restore()
	if got != exact || !strings.Contains(exact, "Too many heapSize") {
		t.Errorf("fast  %s\n exact %s", got, exact)
	}
}
