package apextest

import (
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestReviewHeapTiming(t *testing.T) {
	const dir = "testdata/conformance/heap_check_timing"
	classes := map[string]string{}
	for _, name := range []string{"HeapTimingDescribe", "HeapTimingProbe", "HeapTimingStatic", "HeapTimingTest"} {
		classes[name] = readFixtureFile(t, filepath.Join(dir, "classes", name+".cls"))
	}
	for _, api := range []string{"50.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			index := flowRefsIndex(t, api, classes, nil)
			saved := func(method string) []string {
				var lines []string
				report := Run(index, Options{SelectedClasses: []string{"HeapTimingTest"}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true, LimitMode: vm.LimitModeStrict, debugSink: func(_, _ string, debug []string) { lines = append(lines, debug...) }})
				if report.Summary().Passed != 1 {
					t.Fatalf("%s: %+v", method, report.Suites)
				}
				return lines
			}
			delta := func(lines []string, start, stop string) int {
				t.Helper()
				find := func(key string) int {
					pattern := regexp.MustCompile("\\|" + key + "=([0-9]+)")
					for _, line := range lines {
						if m := pattern.FindStringSubmatch(line); m != nil {
							n, _ := strconv.Atoi(m[1])
							return n
						}
					}
					t.Fatalf("missing %s in %v", key, lines)
					return 0
				}
				return find(stop) - find(start)
			}
			helper := delta(saved("sampleBelow"), "before", "live")
			body := delta(saved("transactionExitBelow"), "before", "live")
			t.Logf("OBS %s strings helper=%d body=%d", api, helper, body)
			if helper != body {
				t.Errorf("append deltas differ: helper=%d body=%d", helper, body)
			}
			if api != "50.0" {
				method := delta(saved("methodBelow"), "before", "cleared")
				loop := delta(saved("loopBodyBelow"), "before", "cleared")
				t.Logf("OBS %s loop deltaDifference=%d", api, loop-method)
				if loop-method != 8 {
					t.Errorf("completed loop adds %d bytes, want 8", loop-method)
				}
			}
			if api == "67.0" {
				const method = "describeSmall"
				org := projectConformanceOrg(t, index, api)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				program, err := vm.CompileAnonymousWithOptions(readFixtureFile(t, filepath.Join(dir, "anonymous", method+".apex")), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				var anonymousLines, namedLines []string
				_, err = runner.execute(program, func(machine *vm.VM) {
					machine.SetLimitMode(vm.LimitModeStrict)
					machine.SetDebugOutputSink(func(event vm.DebugEvent) { anonymousLines = append(anonymousLines, event.Message) })
				})
				if err != nil {
					t.Fatal(err)
				}
				machine := runner.newMachine()
				machine.SetLimitMode(vm.LimitModeStrict)
				machine.SetDebugOutputSink(func(event vm.DebugEvent) { namedLines = append(namedLines, event.Message) })
				const class = "HeapTimingTest"
				testCase, _, err := registerRequestedTestMethod(machine, index, class, method)
				if err != nil {
					t.Fatal(err)
				}
				machine.EnableTestContext()
				invokes, errs := compileTestInvokePrograms([]TestCase{testCase})
				key := testCaseKey(testCase)
				if err := errs[key]; err != nil {
					t.Fatal(err)
				}
				if _, err := machine.ExecuteTestInClass(invokes[key], class); err != nil {
					t.Fatal(err)
				}
				named := delta(namedLines, "afterGlobal", "mapHeap")
				anonymous := delta(anonymousLines, "afterGlobal", "mapHeap")
				t.Logf("OBS %s describe saved=%d anonymous=%d", api, named, anonymous)
				if named != anonymous {
					t.Errorf("describe deltas differ: saved=%d anonymous=%d", named, anonymous)
				}
			}
		})
	}
}
