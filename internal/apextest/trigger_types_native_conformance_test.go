package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func triggerTypeFixture(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata/conformance/types_in_trigger", file))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func triggerTypeProject(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	for _, file := range []string{"MemberLog.cls", "MemberTest.cls", "MemberScope.trigger"} {
		writeTriggerMethodsSource(t, root, file, triggerTypeFixture(t, file), api)
	}
	return root
}

// NATIVE types_in_trigger/org.tsv observe, direct, lines. The assertions
// report all invocations in order, including the return from a nested save.
func TestNativeConformanceTypesInTrigger(t *testing.T) {
	table := func(name string) [][]string {
		var rows [][]string
		for _, line := range strings.Split(strings.TrimSpace(triggerTypeFixture(t, name)), "\n")[1:] {
			rows = append(rows, strings.Split(line, "\t"))
		}
		return rows
	}
	position := regexp.MustCompile(`^[0-9]+:[0-9]+ `)
	cases, rows := table("cases.tsv"), table("org.tsv")
	if len(rows) != 60 || len(rows) != len(cases) {
		t.Fatalf("%d rows for %d cases", len(rows), len(cases))
	}
	for i, row := range rows {
		name, api, route, want := row[0], row[1], row[2], row[3]
		if strings.Join(cases[i][:3], "\t") != strings.Join(row[:3], "\t") {
			t.Fatal("source mismatch", row)
		}
		t.Run(api+"/"+name, func(t *testing.T) {
			if route == "tooling" && name != "lines" {
				source := strings.ReplaceAll(cases[i][3], `\n`, "\n")
				got := triggerMethodsCompile(t, name+".trigger", source, "", api)
				// Tooling returns only the message on a rejected create.
				got = position.ReplaceAllString(got, "")
				if got != want {
					t.Errorf("got %q, want %q", got, want)
				}
				return
			}
			index := loadTestIndex(t, triggerTypeProject(t, api))
			if name == "lines" {
				run := Run(index, Options{SelectedMethod: "cover", CodeCoverage: true, NoDiskCache: true})
				if !run.Summary().OK() || run.Coverage == nil {
					t.Fatalf("coverage: %+v, %s", run.Summary(), firstRunProblem(run))
				}
				for _, c := range run.Coverage.Components {
					if c.Name != "MemberScope" {
						continue
					}
					var lines []string
					for _, line := range c.UncoveredLines {
						lines = append(lines, fmt.Sprint(line))
					}
					missed := strings.Join(lines, ",")
					if strings.HasSuffix(want, " of them") {
						missed = fmt.Sprintf("%d of them", len(lines))
					}
					if got := fmt.Sprintf("%d lines, not covered: %s", c.TotalLines, missed); got != want {
						t.Errorf("got %s, want %s", got, want)
					}
					return
				}
				t.Fatal("missing trigger coverage")
			}
			for _, bound := range []bool{false, true} {
				t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
					defer vm.SetBoundTier(bound)()
					var got string
					if route == "istest" {
						run := Run(index, Options{SelectedMethod: name, NoDiskCache: true, Parallelism: 1})
						if run.Summary().Total != 1 || len(run.ExcludedClasses) != 0 || len(run.NotRun) != 0 {
							t.Fatalf("summary %+v, excluded %+v, not run %+v", run.Summary(), run.ExcludedClasses, run.NotRun)
						}
						got = firstRunProblem(run)
					} else {
						machine, err := NewProjectRuntimeForRequest(index)
						if err != nil {
							t.Fatal(err)
						}
						org := orgFromIndex(index)
						org.APIVersion = api
						machine.SetOrg(&org)
						program, err := vm.CompileAnonymousWithOptions(triggerTypeFixture(t, cases[i][3]), vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						_, err = machine.Execute(program)
						if err == nil {
							t.Fatal("missing observation")
						}
						got = err.Error()
					}
					if !strings.HasSuffix(got, want) {
						t.Errorf("got %q, want %q", got, want)
					}
				})
			}
		})
	}
}

// A cloned request keeps the original source locations for both kinds of
// member. Each cold, memory and disk run starts with fresh trigger state.
func TestTriggerTypeFramesFromCaches(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(EnableDiskCacheForTesting())
	root := triggerTypeProject(t, "68.0")
	for _, route := range []string{"cold", "memory", "disk"} {
		if route == "disk" {
			InvalidateRuntimeCaches()
		}
		index := loadTestIndex(t, root)
		counters := newRunPerfCounters(true)
		_, runtime, err := runtimeFromIndexForExecutionWithSourceDigestsAndPerf(index, nil, newSourceCache(), true, counters)
		if err != nil || runtime.BaseErr != nil || len(runtime.TriggerErrors) != 0 {
			t.Fatalf("%s: %v %v %v", route, err, runtime.BaseErr, runtime.TriggerErrors)
		}
		phases := snapshotPerfCounters(counters).Phases
		if (phases.MemoryCacheHits == 1) != (route == "memory") || (phases.DiskCacheHits == 1) != (route == "disk") {
			t.Fatalf("%s: memory %d, disk %d", route, phases.MemoryCacheHits, phases.DiskCacheHits)
		}
		machine := runtime.restored.CloneMachine(nil)
		org := orgFromIndex(index)
		machine.SetOrg(&org)
		seen := map[int]bool{}
		const file = "MemberScope.trigger"
		machine.SetDebugHooks(vm.DebugHooks{Breakpoints: []vm.DebugBreakpoint{{File: file, Line: 5}, {File: file, Line: 12}}, OnPause: func(p vm.DebugPause) vm.DebugAction {
			if filepath.Base(p.Location.File) != file || len(p.Stack) < 2 {
				t.Errorf("%s: %+v", route, p.Location)
			}
			if _, ok := p.Vars["label"]; !ok {
				t.Errorf("%s: missing enclosing variable at %+v", route, p.Location)
			}
			seen[p.Location.Line] = true
			return vm.DebugActionContinue
		}})
		program, err := vm.CompileAnonymousWithOptions("insert new Account(Name='single');", vm.CompileOptions{APIVersion: "68.0"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
		if !seen[5] || !seen[12] {
			t.Errorf("%s: stops %v", route, seen)
		}
	}
}

// Only the nested method loops, so its statement count distinguishes
// execution on the bound tier from a fallback of the entire trigger.
func TestTriggerMemberBoundExecution(t *testing.T) {
	root := t.TempDir()
	writeTriggerMethodsSource(t, root, "Tally.trigger", `trigger Tally on Account (before insert) {
		Integer total = 0;
		class Counter {
			void add() {
				Integer n = 0;
				for (Integer i = 0; i < 300; i++) {
					n += 1;
				}
				total += n;
			}
		}
		new Counter().add();
		Trigger.new[0].Description = String.valueOf(total);
	}`, "68.0")
	writeTriggerMethodsSource(t, root, "TallyTest.cls", `@IsTest private class TallyTest {
		@IsTest static void insertOne() {
			insert new Account(Name = 'one');
			System.assertEquals('300', [SELECT Description FROM Account].Description);
		}
	}`, "68.0")
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			counts, restore := vm.CountBoundStatements()
			defer restore()
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if !run.Summary().OK() || run.Summary().Passed != 1 {
				t.Fatalf("%+v %s", run.Summary(), firstRunProblem(run))
			}
			b, i := counts()
			if bound && b < 300 || !bound && (b != 0 || i < 300) {
				t.Errorf("bound %d, interpreted %d, refusals %v", b, i, vm.BoundRefusals())
			}
		})
	}
}
