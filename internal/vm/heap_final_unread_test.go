package vm_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/vm"
)

// heapUnreadShapes end near a heap limit. %d is the length of the text that
// goes over it. The caught shapes make their last text after a block was left
// by an exception and before the next statement check.
var heapUnreadShapes = map[string]string{
	"text": "String part = 'x'.repeat(%d);\nInteger seen = part.length();",
	"joined": "List<String> rows = new List<String>();\nString part = 'x'.repeat(%d);\nrows.add(part + 'y');\n" +
		"Integer seen = rows.size();",
	"beside statics": "for (Integer i = 0; i < 40; i++) {\n  HeapHolder.grow(HeapHolder.cache, i);\n}\n" +
		"String part = 'x'.repeat(%d);\nInteger seen = part.length() + HeapHolder.cache.size();",
	"caught": "String part = 'x'.repeat(%d);\nInteger seen = 0;\ntry {\n  if (seen == 0) {\n" +
		"    String inside = 'i'.repeat(300000);\n    seen = inside.length();\n    Integer none = 1 / (seen - seen);\n  }\n" +
		"} catch (MathException e) {\n  seen += (part + 'y').length();\n}\nseen += 1;",
	"caught from a call": "String part = 'x'.repeat(%d);\nHeapHolder missing;\nInteger seen = 0;\ntry {\n  for (Integer i = 0; i < 3; i++) {\n" +
		"    List<String> inside = HeapHolder.fresh(200, i);\n    seen += inside.size();\n    missing.push(inside[0]);\n  }\n" +
		"} catch (NullPointerException e) {\n  seen += (part + 'y').length();\n} finally {\n  seen += 1;\n}",
	// The bound still counts the text of a cleared list, so it is above the
	// figure. The text and the entry of the handler's first statement go over the
	// limit together, but the figure of the last statement and the text do not.
	"caught, then grown": "String part = 'x'.repeat(%d);\nList<String> gone = new List<String>{ 'g'.repeat(20000) };\ngone.clear();\n" +
		"Map<String, String> kept = new Map<String, String>();\nInteger seen = 0;\n" +
		"try {\n  seen = 1 / seen;\n} catch (MathException e) {\n  seen = (kept.put('a', 'q'.repeat(5000)) + part + 'y').length();\n}",
	"uncaught": "String part = 'x'.repeat(%d);\nInteger seen = part.length();\nif (seen > 0) {\n  String inside = part + 'z';\n" +
		"  seen = inside.length();\n  Integer none = 1 / (seen - seen);\n}",
}

type heapUnreadCase struct {
	bound  string // the mode of the heap bound, "" measures after every statement
	cap    int    // 0 keeps the native limits
	unread bool
}

// heapUnreadRun returns what the program did and saw, without the figure at
// its end, and how often that figure was worked out.
func heapUnreadRun(t *testing.T, fixture *heapReceiverFixture, source string, c heapUnreadCase) (string, int64) {
	t.Helper()
	defer vm.SetHeapBoundForTest(c.bound, false, 0)()
	machine := vm.New(nil)
	machine.SetTraceEnabled(false)
	org := fixture.org.CloneRuntimeForApexTest()
	machine.SetOrg(&org)
	if err := apextest.RegisterProjectRuntime(machine, fixture.index); err != nil {
		t.Fatal(err)
	}
	machine.SetLimitMode(vm.LimitModeStrict)
	machine.IgnoreLimitViolations()
	if c.cap != 0 {
		caps, _ := vm.LimitCapsForProfile("default")
		caps.HeapSize = c.cap
		machine.SetLimitCaps(caps)
	}
	if c.unread {
		machine.IgnoreFinalHeapSize()
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	out := fmt.Sprintf("seen=%d err=%v", result.Vars["seen"].Int, err)
	if fault, ok := err.(*vm.RuntimeError); ok {
		out += fmt.Sprintf(" at %v", fault.Stack)
	}
	return out, vm.HeapBoundSettledForTest()
}

// A cap that a caller set reports in words of its own.
func overHeapLimit(outcome string) bool {
	return strings.Contains(outcome, "heap size too large") || strings.Contains(outcome, "Too many heapSize")
}

// heapUnreadLimits fill most of the heap first: a single text has at most ten
// million characters. Only the native limits ask for the figure before a text
// is made, so they get most shapes.
var heapUnreadLimits = []struct {
	cap, texts, length int
	shapes             []string
}{
	{6_000_000, 0, 0, []string{"beside statics", "caught"}},
	{12_000_000, 1, 4_000_000, []string{"text", "uncaught"}},
	{0, 5, 9_000_000, []string{"joined", "caught", "caught from a call", "caught, then grown", "uncaught"}},
}

// Whether a program goes over a heap limit does not depend on the figure at
// the end of a run. The last text that fits and the first that does not are
// the same when every statement is measured, when the bound skips checks, and
// when nobody reads the figure. 6 and 12 MB are caps that a caller sets; the
// native limits throw at about 50 MiB, far above what they report.
func TestUnreadFinalHeapFigureDecidesNoLimit(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	for _, limit := range heapUnreadLimits {
		filled := fmt.Sprintf("List<String> filler = new List<String>();\nfor (Integer f = 0; f < %d; f++) {\n"+
			"  filler.add('f'.repeat(%d));\n}\n", limit.texts, limit.length)
		for _, name := range limit.shapes {
			run := func(size int, bound string, unread bool) string {
				out, _ := heapUnreadRun(t, fixture, filled+fmt.Sprintf(heapUnreadShapes[name], size), heapUnreadCase{bound, limit.cap, unread})
				return out
			}
			fits, over := 1, 9_990_000
			if low, high := run(fits, "fast", true), run(over, "fast", true); overHeapLimit(low) || !overHeapLimit(high) {
				t.Fatalf("%s, cap %d: %d characters: %s\n%d characters: %s", name, limit.cap, fits, low, over, high)
			}
			for over-fits > 1 {
				if middle := (fits + over) / 2; overHeapLimit(run(middle, "fast", true)) {
					over = middle
				} else {
					fits = middle
				}
			}
			t.Logf("%s, cap %d: %d characters fit", name, limit.cap, fits)
			for _, size := range []int{fits, over} {
				exact := run(size, "", false)
				if overHeapLimit(exact) != (size == over) {
					t.Errorf("%s, cap %d, %d characters, every statement measured: %s", name, limit.cap, size, exact)
				}
				for _, unread := range []bool{false, true} {
					if got := run(size, "fast", unread); got != exact {
						t.Errorf("%s, cap %d, %d characters, unread %v:\n got  %s\n want %s", name, limit.cap, size, unread, got, exact)
					}
				}
			}
		}
	}
}

// Without a reader no run works the figure out as it ends or as an exception
// leaves a block. With one the figure is the same as before.
func TestUnreadFinalHeapFigureIsNotWorkedOut(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	for name, shape := range heapUnreadShapes {
		source := fmt.Sprintf(shape, 100)
		read, settled := heapUnreadRun(t, fixture, source, heapUnreadCase{bound: "fast"})
		if settled == 0 {
			t.Errorf("%s: a caller that reads the figure got none", name)
		}
		unread, settled := heapUnreadRun(t, fixture, source, heapUnreadCase{bound: "fast", unread: true})
		if settled != 0 {
			t.Errorf("%s: the figure was worked out %d times for nobody", name, settled)
		}
		if read != unread {
			t.Errorf("%s: read %s, unread %s", name, read, unread)
		}
	}
}

// The figure from before an exception can spare a statement that adds to the
// heap and repeats a text a walk that would refuse it. A test class that names
// repeat keeps that figure, whatever kind of member names it.
func TestUnreadFinalHeapFigureKeepsRepeatedTexts(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	index := heapBoundIndex(t)
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	lines := heapBoundProjectRun(index, "HeapRepeat50Test", "HeapRepeat62Test", "HeapRepeat67Test",
		"HeapRepeatCallsTest", "HeapRepeatKeywordTest", "HeapRepeatSetupTest", "HeapRepeatGetterTest", "HeapRepeatInnerTest", "HeapRepeatInheritsTest")
	if len(lines) != 15 {
		t.Fatalf("ran %d methods, want 15: %s", len(lines), lines)
	}
	for _, line := range lines {
		if !strings.HasSuffix(line, " pass") {
			t.Error(line)
		}
	}
}

// A machine can run one program after another without a new set of limits. What
// the first one built and dropped says nothing about the first statement of the
// next.
func TestUnreadFinalHeapFigureDoesNotReachTheNextRun(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	const dropped = `List<String> gone = new List<String>();
for (Integer i = 0; i < 5; i++) { gone.add('g'.repeat(9000000 - i)); }
gone.clear();
HeapHolder.registry.put(0, new HeapHolder());`
	// One statement, without a call of Apex code: a second one would already see
	// a figure of this run.
	const next = `Integer seen = (HeapHolder.registry.get(0).byKey.put('a', 'a'.repeat(9000000)) == null ? 1 : 0) +
  (HeapHolder.registry.get(0).byKey.put('b', 'b'.repeat(9000000)) == null ? 1 : 0) +
  (HeapHolder.registry.get(0).byKey.put('c', 'c'.repeat(9000000)) == null ? 1 : 0) +
  (HeapHolder.registry.get(0).byKey.put('d', 'd'.repeat(9000000)) == null ? 1 : 0) +
  (HeapHolder.registry.get(0).byKey.put('e', 'e'.repeat(9000000)) == null ? 1 : 0) +
  ('r'.repeat(9000000) + 's').length();`
	for _, c := range []heapUnreadCase{{bound: ""}, {bound: "fast"}, {bound: "fast", unread: true}} {
		restore := vm.SetHeapBoundForTest(c.bound, false, 0)
		machine := vm.New(nil)
		machine.SetTraceEnabled(false)
		org := fixture.org.CloneRuntimeForApexTest()
		machine.SetOrg(&org)
		if err := apextest.RegisterProjectRuntime(machine, fixture.index); err != nil {
			t.Fatal(err)
		}
		machine.SetLimitMode(vm.LimitModeStrict)
		machine.IgnoreLimitViolations()
		if c.unread {
			machine.IgnoreFinalHeapSize()
		}
		for _, source := range []string{dropped, next} {
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Errorf("%+v: %v", c, err)
			}
		}
		restore()
	}
}

// What a program reads of its own heap is measured where it reads it.
func TestUnreadFinalHeapFigureLeavesReadingsAlone(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	const source = `Integer seen = 0;
for (Integer i = 0; i < 4; i++) {
  try {
    List<String> inside = HeapHolder.fresh(20 + i, i);
    HeapHolder.cache.addAll(inside);
    if (inside.size() > 21) { Integer none = 1 / (i - i); }
    seen = seen * 3 + Limits.getHeapSize();
  } catch (MathException e) {
    seen = seen * 3 + Limits.getHeapSize();
  }
}
seen = seen * 3 + Limits.getHeapSize();`
	want, _ := heapUnreadRun(t, fixture, source, heapUnreadCase{bound: "fast"})
	got, _ := heapUnreadRun(t, fixture, source, heapUnreadCase{bound: "fast", unread: true})
	if got != want || !strings.Contains(want, "err=<nil>") {
		t.Fatalf("readings %s, want %s", got, want)
	}
}

// The trace of a test shows the figure at its end. It is the one of a run that
// measures every statement.
func TestTracedTestShowsTheFinalHeapFigure(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	index := heapBoundIndex(t)
	figures := func(bound string) (out []string) {
		defer vm.SetHeapBoundForTest(bound, false, 0)()
		report := apextest.Run(index, apextest.Options{NoDiskCache: true, SelectedClasses: []string{"HeapWritesTest", "HeapCallbackTest"}, TraceAll: true})
		for _, suite := range report.Suites {
			for _, c := range suite.Cases {
				last := "none"
				for _, event := range c.Trace {
					if event.Name == "apex.limits" {
						last = fmt.Sprint(event.Args["heapSize"])
					}
				}
				out = append(out, c.MethodName+" "+last)
			}
		}
		sort.Strings(out)
		return out
	}
	want, got := figures(""), figures("fast")
	if len(want) < 8 || strings.Contains(strings.Join(want, "\n"), " none") {
		t.Fatalf("no figures to compare: %s", want)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("figures in the traces\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	t.Log(want)
}

// A test that starts a job, a window of its own or an event subscriber puts its
// limits aside. The figure of its last statement is not worked out for that
// either. What the jobs, the subscribers and the test read stays the same.
func TestUnreadHeapFigureIsNotWorkedOutForJobs(t *testing.T) {
	index := heapBoundIndex(t)
	want := heapBoundBaseline(t, index, "HeapWindowTest")
	defer vm.SetHeapFullWalkVerification(false, false)()
	defer vm.SetHeapBoundForTest("fast", false, 0)()
	got := heapBoundProjectRun(index, "HeapWindowTest")
	if len(got) != 4 || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("outcomes\n%s\nwant those of a run that measures every statement\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, line := range got {
		if !strings.Contains(line, "readings ") {
			t.Error(line)
		}
		t.Log(line)
	}
	if settled := vm.HeapBoundSettledForTest(); settled != 0 {
		t.Errorf("the figure was worked out %d times for nobody", settled)
	}
}
