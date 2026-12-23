package vm_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/vm"
)

// heapNativeRun executes source under the native limits and returns what the
// run shows: the exception with its line and figure, and the final heap. A
// caller that reads limit violations sees those too.
func heapNativeRun(t *testing.T, fixture *heapReceiverFixture, source string, violations bool) string {
	t.Helper()
	machine := vm.New(nil)
	machine.SetTraceEnabled(false)
	org := fixture.org.CloneRuntimeForApexTest()
	machine.SetOrg(&org)
	if err := apextest.RegisterProjectRuntime(machine, fixture.index); err != nil {
		t.Fatal(err)
	}
	machine.SetLimitMode(vm.LimitModeStrict)
	if !violations {
		machine.IgnoreLimitViolations()
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	out := fmt.Sprintf("heap=%d", result.Limits.HeapSize)
	if violations {
		out += fmt.Sprintf(" violations=%v", result.LimitViolations)
	}
	if fault, ok := err.(*vm.RuntimeError); ok {
		return fmt.Sprintf("%s %s: %s %v", out, fault.Type, fault.Message, fault.Stack)
	}
	return fmt.Sprintf("%s err=%v", out, err)
}

// heapNativePrograms hold heaps around the point where Salesforce throws.
func heapNativePrograms() map[string]string {
	hold := func(rows int) string {
		return fmt.Sprintf("String chunk = 'x'.repeat(100000);\nList<String> rows = new List<String>();\n"+
			"for (Integer i = 0; i < %d; i++) {\n  rows.add(chunk + i);\n}\n", rows)
	}
	programs := map[string]string{
		"between":  hold(300) + "Integer total = 0;\nfor (Integer i = 0; i < 300; i++) {\n  total += rows[i].length();\n}",
		"freed":    hold(300) + "rows.clear();\nfor (Integer i = 0; i < 50; i++) {\n  rows.add('r' + i);\n}",
		"crossing": hold(600),
		"regrown":  "Integer done = 0;\nfor (Integer round = 0; round < 5; round++) {\n" + hold(300) + "done += rows.size();\n}",
		"statics":  "HeapHolder.unit = 100000;\nfor (Integer i = 0; i < 600; i++) {\n  HeapHolder.grow(HeapHolder.cache, i);\n}",
		"fields":   "HeapHolder.unit = 100000;\nHeapHolder h = new HeapHolder();\nfor (Integer i = 0; i < 600; i++) {\n  h.push(HeapHolder.big(i));\n}",
		"caught":   "try {\n" + hold(600) + "} catch (Exception e) {\n  System.debug(e);\n}",
	}
	// 520 rows and their chunk leave about 325,000 bytes. A string that is
	// allocated but never stored crosses the point inside its statement.
	for _, size := range []int{100000, 150000, 160000, 162000, 163000, 164000, 170000, 200000, 320000, 330000, 400000} {
		big := fmt.Sprintf("String big = 'y'.repeat(%d);\n", size)
		programs[fmt.Sprintf("temporary %d", size)] = hold(520) + big + "Integer total = 0;\nfor (Integer i = 0; i < 20; i++) {\n  total += (big + i).length();\n}"
		programs[fmt.Sprintf("argument %d", size)] = hold(520) + big + "for (Integer i = 0; i < 20; i++) {\n  rows.add(big + i);\n}"
		programs[fmt.Sprintf("helper %d", size)] = hold(520) + fmt.Sprintf("HeapHolder.unit = %d;\nInteger total = 0;\nfor (Integer i = 0; i < 20; i++) {\n  total += HeapHolder.big(i).length();\n}", size)
	}
	return programs
}

// The statement a native heap LimitException lands on, its figure and the
// final heap are the same with the bound on, whether or not the caller reads
// limit violations.
func TestHeapBoundFastMatchesExactAtNativeThreshold(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	threw := 0
	for name, source := range heapNativePrograms() {
		for _, violations := range []bool{false, true} {
			restore := vm.SetHeapBoundForTest("", false, 0)
			want := heapNativeRun(t, fixture, source, violations)
			restore()
			restore = vm.SetHeapBoundForTest("fast", false, 0)
			got := heapNativeRun(t, fixture, source, violations)
			skipped, _, _ := vm.HeapBoundCountsForTest()
			restore()
			if strings.Contains(want, "Apex heap size too large") {
				threw++
			}
			if skipped == 0 {
				t.Errorf("%s: no statement check was skipped", name)
			}
			if got != want {
				t.Errorf("%s (violations read: %v):\n fast  %s\n exact %s", name, violations, got, want)
			}
		}
	}
	if runs := 2 * len(heapNativePrograms()); threw < runs/4 || threw > runs*3/4 {
		t.Errorf("%d of %d runs threw; the programs no longer straddle the point", threw, runs)
	}
}

func TestHeapBoundNeverBelowExactAboveReportedLimit(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	for _, variant := range heapBoundVerifyVariants {
		restore := vm.SetHeapBoundForTest("verify", variant.untrack, variant.every)
		for _, source := range heapNativePrograms() {
			heapNativeRun(t, fixture, source, false)
		}
		reportHeapBoundViolations(t, variant.name)
		restore()
	}
}
