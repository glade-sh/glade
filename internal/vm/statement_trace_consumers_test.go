package vm_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/apexcov"
	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/profile"
	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/vm"
)

func TestStatementTraceConsumers(t *testing.T) {
	const file = "TraceSample.cls"
	const body = "" +
		"    Integer total = 0;\n" +
		"    for (Integer i = 0; i < 3; i++) {\n" +
		"      if (i == 1) {\n" +
		"        continue;\n" +
		"      }\n" +
		"      total += i;\n" +
		"      System.debug(total);\n" +
		"    }\n" +
		"    System.assertEquals(2, total);\n" +
		"    System.debug('done');\n"
	method, err := vm.CompileAnonymous("\n\n" + body)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := vm.CompileAnonymous("TraceSample.run();")
	if err != nil {
		t.Fatal(err)
	}
	component := &apexcov.Component{
		Name: "TraceSample",
		Kind: apexcov.KindClass,
		File: file,
		Plan: apexcov.NewPlan(file, "public class TraceSample {\n  public static void run() {\n"+body+"  }\n}\n"),
	}
	project := apexcov.NewProject([]*apexcov.Component{component})
	var baselineLimits vm.Limits
	var baselineWork vm.WorkCounts

	// Digests of the deterministic outputs on phase 1 (8f5d2352d30a).
	for _, mode := range []struct {
		name           string
		log, cov, prof bool
		digest         string
	}{
		{name: "off", digest: "88d2f2b0f7743a6f9e5dfe77f7962d5f8aff1ed65324de5e382751b2d397a245"},
		{name: "debug-log", log: true, digest: "6641356ade1b0a436f4882caf17b452055e7daea3758ea71bb29dd019d274b1a"},
		{name: "coverage", cov: true, digest: "abc3ca308a0babc96acbf2f284525fe6ac0254dfa780205f4ad064099d257523"},
		{name: "profile", prof: true, digest: "e7d9f2db47710a52a90a156b6189af57e5015607932429df88c1bbdf39d90754"},
		{name: "all", log: true, cov: true, prof: true, digest: "8ef4563c642fbf6f678ef3426d92dc7ffab0e6df6b6608df0b70ba6472228a9c"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			machine := vm.New(nil)
			machine.SetTraceEnabled(mode.log || mode.prof)
			if err := machine.RegisterClass(vm.Class{Name: component.Name}); err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterMethod(vm.Method{
				Name: "TraceSample.run", ClassName: component.Name, ReturnType: "void",
				IsStatic: true, Program: method, File: file, Line: 2, Column: 3,
			}); err != nil {
				t.Fatal(err)
			}
			recorder := apexcov.NewRecorder()
			if mode.cov {
				machine.SetCoverage(recorder)
			}
			result, err := machine.Execute(entry)
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{"0", "2", "done"}; !reflect.DeepEqual(result.Debug, want) {
				t.Fatalf("debug output = %q, want %q", result.Debug, want)
			}
			if (len(result.Trace) != 0) != (mode.log || mode.prof) {
				t.Fatalf("trace length = %d", len(result.Trace))
			}
			work := machine.WorkCounts()
			if mode.name == "off" {
				baselineLimits = result.Limits
				baselineWork = work
			}
			if result.Limits != baselineLimits {
				t.Fatalf("limits = %+v, want %+v", result.Limits, baselineLimits)
			}
			if work != baselineWork {
				t.Fatalf("work counts = %+v, want %+v", work, baselineWork)
			}
			snapshot := struct {
				Debug       []string
				DebugEvents []vm.DebugEvent
				Work        vm.WorkCounts
				Limits      vm.Limits
				Violations  []vm.LimitViolation
				Statements  []trace.Event
				Log         string
				Coverage    *apexcov.Lines
				Profile     []profile.Entry
			}{
				Debug: result.Debug, DebugEvents: result.DebugEvents, Work: work,
				Limits: result.Limits, Violations: result.LimitViolations,
			}
			for _, event := range result.Trace {
				if event.Category == "apex.statement" {
					snapshot.Statements = append(snapshot.Statements, event)
				}
			}
			if mode.log {
				snapshot.Log = apexlog.Format(&result, nil, apexlog.Options{UserID: "fixture", Username: "fixture"})
			}
			if mode.cov {
				lines := apexcov.Union(component.Plan.Lines, project.Resolve(recorder)[component])
				snapshot.Coverage = &lines
				if len(lines.Covered) == 0 {
					t.Fatal("coverage recorder did not resolve any executed lines")
				}
			}
			if mode.prof {
				snapshot.Profile = profile.Analyze(trace.NewDocument(result.Trace)).Statements
				if len(snapshot.Profile) == 0 {
					t.Fatal("profile did not include executed statements")
				}
			}
			data, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			got := fmt.Sprintf("%x", sha256.Sum256(data))
			if got != mode.digest {
				t.Fatalf("output differs from phase 1 (%s): %s", mode.digest, data)
			}
		})
	}
}

func BenchmarkStatementTracing(b *testing.B) {
	for _, workload := range []struct {
		name       string
		iterations int
		trace      bool
	}{
		{"off", 200, false},
		{"on", 200, true},
		{"capped", 12000, true},
	} {
		b.Run(workload.name, func(b *testing.B) {
			source := "Integer total = 0;\nfor (Integer i = 0; i < " + strconv.Itoa(workload.iterations) + "; i++) {\n    total += i;\n}\n"
			program, err := vm.CompileAnonymous(source)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				machine := vm.New(nil)
				machine.SetTraceEnabled(workload.trace)
				result, err := machine.Execute(program)
				if err != nil {
					b.Fatal(err)
				}
				if workload.name == "capped" && (len(result.Trace) == 0 || result.Trace[len(result.Trace)-1].Name != "apex.trace.truncated") {
					b.Fatal("benchmark did not fill the trace")
				}
			}
		})
	}
}
