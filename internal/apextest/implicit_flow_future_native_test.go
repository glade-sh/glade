package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/vm"
)

func TestImplicitFlowFutureNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_flow_future"
	path := filepath.Join(dir, "org.tsv")
	rows, err := readTSV(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 58 {
		t.Fatalf("got %d native observations, want 57", len(rows)-1)
	}
	for i, row := range rows[1:] {
		probe, route, api, want := row[0], row[1], row[2], row[3]
		method, markers := strings.CutSuffix(probe, ".markers")
		t.Run(api+"/"+probe, func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", probe, path, i+2, route, api)
			version := strings.TrimSuffix(api, ".0")
			source := func(name string) string {
				return strings.ReplaceAll(neighborSource(t, dir, name), "VERSION", version)
			}
			testName := "GroveFlowTest" + version
			classes := map[string]string{
				"GroveFlowWork" + version: source("GroveFlowWork.cls"),
				testName:                  source("GroveFlowTest.cls"),
			}
			files := map[string]string{
				"force-app/main/default/flows/GroveSubmit" + version + ".flow-meta.xml": source("GroveSubmit.flow-meta.xml"),
			}
			index := flowRefsIndex(t, api, classes, files)
			opts := Options{SelectedClasses: []string{testName}, SelectedMethod: method, LimitMode: vm.LimitModeStrict, NoDiskCache: true, Parallelism: 1, TraceAll: true}
			if markers {
				// Observe the same two phases as the runner, keeping the test-body log boundary.
				cases := Discover(index, opts)
				if len(cases) != 1 {
					t.Fatalf("expected one saved test, got %d", len(cases))
				}
				key := testCaseKey(cases[0])
				methods, methodErr := compileTestMethodsForIndex(&index, cases)
				programs, programErr := compileTestInvokePrograms(cases)
				if methodErr[key] != nil || programErr[key] != nil {
					t.Fatalf("compile: %v %v", methodErr[key], programErr[key])
				}
				org := orgFromIndex(index)
				machine := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine()
				machine.EnableTestContext()
				machine.SetLimitMode(opts.LimitMode)
				if err := machine.RegisterMethod(methods[key]); err != nil {
					t.Fatal(err)
				}
				result, err := machine.ExecuteTestInClass(programs[key], testName)
				if err != nil {
					t.Fatal(err)
				}
				body := strings.Join(result.Debug, ", ")
				boundary := len(result.Debug)
				if err := machine.DrainTestMethodAsync(&result); err != nil {
					t.Fatal(err)
				}
				got := "Pass | " + body + " | " + strings.Join(result.Debug[boundary:], ", ")
				if got != want {
					t.Fatalf("native %q; Glade %q", want, got)
				}
				return
			}
			var debug []string
			opts.debugSink = func(_, _ string, lines []string) { debug = append(debug, lines...) }
			report := Run(index, opts)
			if method == "acceptWork" {
				wantDebug := []string{"GroveFlowSubmitted" + version, "GroveFlowSuccess" + version}
				if !slices.Equal(debug, wantDebug) {
					t.Fatalf("saved test debug %q, want %q", debug, wantDebug)
				}
			}
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("missing saved test result: %+v", report.Summary())
			}
			c := report.Suites[0].Cases[0]
			var got string
			switch c.Status {
			case testreport.StatusPass:
				got = "Pass"
			case testreport.StatusFail:
				if c.Problem == nil {
					t.Fatal("missing test failure")
				}
				got = "Fail: " + c.Problem.Type + ": " + c.Problem.Message
			default:
				t.Fatalf("unexpected test status %s", c.Status)
			}
			if got != want {
				t.Fatalf("native %q; Glade %q", want, got)
			}
			callback := "apex.method.GroveFlowWork" + version + ".runLater"
			acceptWork := "apex.method." + testName + ".acceptWork"
			calls := 0
			completedBeforeCallback := false
			for _, event := range c.Trace {
				switch {
				case event.Phase == trace.PhaseComplete && event.Name == acceptWork:
					completedBeforeCallback = calls == 0
				case event.Phase == trace.PhaseInstant && event.Name == callback:
					calls++
				}
			}
			if method == "acceptWork" && !completedBeforeCallback {
				t.Fatalf("%s did not complete before %s entered", acceptWork, callback)
			}
			if calls != 1 {
				t.Fatalf("implicit completion entered %s %d times, want 1", callback, calls)
			}
		})
	}
}
