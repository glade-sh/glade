package apextest

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

type sourceBoundaryRow struct {
	API, ID, Route, Source, ClassName string
	Classes, Objects, Triggers        map[string]string
	Native                            json.RawMessage
}

func sourceBoundaryRows(t *testing.T, group string) []sourceBoundaryRow {
	t.Helper()
	dir := "testdata/conformance/source_boundary/" + group + "/"
	raw, err := os.ReadFile(dir + "cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []sourceBoundaryRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	native, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	answers := map[string]json.RawMessage{}
	for _, line := range strings.Split(strings.TrimSuffix(string(native), "\n"), "\n")[1:] {
		fields := strings.SplitN(line, "\t", 4)
		if len(fields) != 4 || !json.Valid([]byte(fields[3])) {
			t.Fatal("invalid native row", line)
		}
		key := strings.Join(fields[:3], "\t")
		if _, ok := answers[key]; ok {
			t.Fatal("duplicate native row", key)
		}
		answers[key] = json.RawMessage(fields[3])
	}
	templates := make([]sourceBoundaryRow, 0)
	for _, row := range rows {
		key := strings.Join([]string{row.API, row.Route, row.ID}, "\t")
		var want, got any
		if json.Unmarshal(answers[key], &want) != nil || json.Unmarshal(row.Native, &got) != nil || !reflect.DeepEqual(want, got) {
			t.Fatal("missing or different native answer", key)
		}
		delete(answers, key)
		switch row.API {
		case "62.0":
			templates = append(templates, row)
		case "67.0", "68.0":
		default:
			t.Fatal("unexpected source fixture version", row.API)
		}
	}
	for version := 50; version <= 68; version++ {
		if version == 62 || version == 67 || (version == 68 && group == "heap") {
			continue
		}
		for _, template := range templates {
			row := template.atVersion(version)
			key := strings.Join([]string{row.API, row.Route, row.ID}, "\t")
			if row.Native = answers[key]; row.Native == nil {
				t.Fatal("missing native answer", key)
			}
			rows = append(rows, row)
			delete(answers, key)
		}
	}
	if len(answers) != 0 {
		t.Fatalf("%d native answers lack source fixtures", len(answers))
	}
	return rows
}

// The source fixtures suffix versioned class and trigger names with the API
// major. All other source, metadata, and line breaks are preserved.
func (row sourceBoundaryRow) atVersion(version int) sourceBoundaryRow {
	major := strconv.Itoa(version)
	row.API = major + ".0"
	names := []string{row.ClassName}
	for name := range row.Triggers {
		names = append(names, name)
	}
	for name := range row.Classes {
		names = append(names, name)
	}
	var pairs []string
	for _, name := range names {
		if base, ok := strings.CutSuffix(name, "62"); ok {
			pairs = append(pairs, name, base+major)
		}
	}
	rename := strings.NewReplacer(pairs...).Replace
	components := func(original map[string]string) map[string]string {
		versioned := make(map[string]string, len(original))
		for name, source := range original {
			versioned[rename(name)] = rename(source)
		}
		return versioned
	}
	row.ClassName, row.Source = rename(row.ClassName), rename(row.Source)
	row.Classes, row.Triggers = components(row.Classes), components(row.Triggers)
	row.Native = nil
	return row
}

func TestMissingBindSourceNativeConformance(t *testing.T) {
	runSourceBoundaryNativeConformance(t, "bind", 228)
}

// NATIVE testdata/conformance/source_boundary/observations/org.tsv rows 3 and 115:
// the API 50.0 and 66.0 anonymous callers appear after FrameSample.observe.
func TestSparseObjectSourceNativeConformance(t *testing.T) {
	runSourceBoundaryNativeConformance(t, "observations", 133)
}
func TestProjectionSourceNativeConformance(t *testing.T) {
	runSourceBoundaryNativeConformance(t, "projection", 38)
}

func TestSourceDefaultsNativeConformance(t *testing.T) {
	runSourceBoundaryNativeConformance(t, "defaults", 38)
}

func TestHeapGrowthSourceNativeConformance(t *testing.T) {
	runSourceBoundaryNativeConformance(t, "heap", 55)
}

func runSourceBoundaryNativeConformance(t *testing.T, group string, count int) {
	t.Helper()
	rows := sourceBoundaryRows(t, group)
	if len(rows) != count {
		t.Fatalf("native rows=%d, want %d", len(rows), count)
	}
	for _, row := range rows {
		t.Run(row.API+"/"+row.ID+"/"+row.Route, func(t *testing.T) {
			classes := map[string]string{}
			for name, source := range row.Classes {
				classes[name] = source
			}
			if row.Route != "anonymous" {
				classes[row.ClassName] = row.Source
			}
			index := nativeBoundaryIndex(t, row.API, classes, row.Objects)
			analysis := sema.Analyze(index)
			if row.Route == "anonymous" {
				analysis = sema.AnalyzeAnonymous(index, row.Source, row.API)
			}
			var native struct {
				Compiled                         bool
				CompileProblem, ExceptionMessage string
				Line, Column                     string
				Failures                         []struct {
					Problem                  string
					LineNumber, ColumnNumber int
				}
				Tests []struct{ MethodName, Outcome, Message, StackTrace string }
			}
			if row.Route == "queueable" || row.Route == "isTest" && (group == "observations" || group == "heap") {
				if err := json.Unmarshal(row.Native, &native.Tests); err != nil {
					t.Fatal(err)
				}
			} else if err := json.Unmarshal(row.Native, &native); err != nil {
				t.Fatal(err)
			}
			wantCompile := native.CompileProblem
			if len(native.Failures) > 0 {
				wantCompile = native.Failures[0].Problem
			}
			if wantCompile != "" {
				for _, d := range analysis.Diagnostics {
					if d.Severity == diagnostic.Error && (d.Message == wantCompile || d.NativeMessage == wantCompile) {
						if row.ID == "dynamic-map" {
							line, _ := strconv.Atoi(native.Line)
							column, _ := strconv.Atoi(native.Column)
							if len(native.Failures) > 0 {
								line, column = native.Failures[0].LineNumber, native.Failures[0].ColumnNumber
							}
							if d.Range == nil || d.Range.Start.Line != line || d.Range.Start.Column != column {
								t.Fatalf("native qualifier at %d:%d; Glade range=%+v", line, column, d.Range)
							}
						}
						return
					}
				}
				t.Fatalf("native compile rejection <%s>; Glade diagnostics=%v", wantCompile, analysis.Diagnostics)
			}
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native compiled; Glade diagnostics=%v %v", index.Diagnostics, analysis.Diagnostics)
			}
			want := native.ExceptionMessage
			var wantStack string
			if len(native.Tests) > 0 {
				method := "observe"
				if group == "observations" {
					method = row.ID
				}
				for _, test := range native.Tests {
					if test.MethodName == method {
						want = test.Message
						wantStack = test.StackTrace
					}
				}
			}
			if want == "" {
				t.Fatal("missing native execution answer")
			}
			var got string
			if row.Route == "anonymous" {
				program, err := vm.CompileAnonymousWithOptions(row.Source, vm.CompileOptions{APIVersion: row.API})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				_, err = runner.execute(program, func(machine *vm.VM) {
					if group == "heap" {
						machine.SetLimitMode(vm.LimitModeStrict)
					}
				})
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) {
					t.Fatalf("native execution failed <%s>; Glade=%v", want, err)
				}
				got = runtimeErr.Type + ": " + runtimeErr.ExceptionMessage()
				var nativeStack struct{ ExceptionStackTrace *string }
				if err := json.Unmarshal(row.Native, &nativeStack); err != nil {
					t.Fatal(err)
				}
				if group == "heap" {
					if nativeStack.ExceptionStackTrace == nil {
						t.Fatal("missing native anonymous stack")
					}
					if stack, ok := runtimeErr.CapturedAnonymousStackTrace(); !ok || stack != *nativeStack.ExceptionStackTrace || runtimeErr.ApexStackTraceString() != stack {
						t.Fatalf("anonymous stack=%q captured=%v log=%q, native %q", stack, ok, runtimeErr.ApexStackTraceString(), *nativeStack.ExceptionStackTrace)
					}
				}
			} else {
				method := "observe"
				if group == "observations" {
					method = row.ID
				}
				mode := vm.LimitModePermissive
				if group == "heap" {
					mode = vm.LimitModeStrict
				}
				run := Run(index, Options{SelectedClasses: []string{row.ClassName}, SelectedMethod: method, LimitMode: mode, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("native execution failed <%s>; Glade=%+v", want, run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				got = problem.Type + ": " + problem.Message
				if len(native.Tests) > 0 {
					assertNativeReportStack(t, run, wantStack)
				}
			}
			normalize := func(s string) string {
				if _, payload, found := strings.Cut(s, "OBS|"); found {
					return payload
				}
				return s
			}
			// The VM exposes qualified exception types; the test report may omit System.
			got = strings.TrimPrefix(got, "System.")
			want = strings.TrimPrefix(want, "System.")
			if group == "heap" && (row.API == "62.0" || row.API == "67.0" || row.API == "68.0") {
				name, route, method := row.ID, "saved", "observe"
				if name == "growth" {
					name = "growth-1"
				}
				if row.Route == "anonymous" {
					route, method = "anonymous", ""
				}
				capture := heapCaptureConditions(t)[[4]string{row.API, name, route, method}]
				if "System."+got != capture["low"] || "System."+want != capture["high"] {
					t.Errorf("heap at throw %q, archive %q, native low %q and high %q", got, want, capture["low"], capture["high"])
				}
				return
			}
			observed, expected := normalize(got), normalize(want)
			var observedJSON, expectedJSON any
			if json.Unmarshal([]byte(observed), &observedJSON) == nil && json.Unmarshal([]byte(expected), &expectedJSON) == nil {
				if reflect.DeepEqual(observedJSON, expectedJSON) {
					return
				}
			} else if observed == expected {
				return
			}
			{
				t.Fatalf("native <%s>; Glade <%s>", want, got)
			}
		})
	}
}

func assertNativeReportStack(t *testing.T, run testreport.Run, want string) {
	t.Helper()
	if want == "" {
		t.Fatal("missing native Apex stack")
	}
	var report bytes.Buffer
	if err := testreport.WriteJSON(&report, run); err != nil {
		t.Fatal(err)
	}
	var decoded testreport.Run
	if err := json.Unmarshal(report.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Suites) != 1 || len(decoded.Suites[0].Cases) != 1 || decoded.Suites[0].Cases[0].Problem == nil {
		t.Fatal("missing serialized Apex failure")
	}
	if got := decoded.Suites[0].Cases[0].Problem.ApexStackTrace; got != want {
		t.Errorf("JSON Apex stack = %q, want %q", got, want)
	}
	report.Reset()
	if err := testreport.WriteConsole(&report, run); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.String(), "\n  "+want+"\n") {
		t.Errorf("console report is missing Apex stack %q", want)
	}
}

func TestTriggerSourceNativeConformance(t *testing.T) {
	rows := sourceBoundaryRows(t, "trigger")
	if len(rows) != 76 {
		t.Fatalf("native trigger rows=%d, want 76", len(rows))
	}
	for _, row := range rows {
		t.Run(row.API+"/"+row.ID, func(t *testing.T) {
			var cell dependencyGateCell
			cell.API, cell.Classes, cell.Triggers = row.API, row.Classes, row.Triggers
			index := dependencyGateIndex(t, cell)
			gate := dependencyGateExclusions(t, index)
			var native struct {
				Failures []struct {
					FullName, ComponentType, Problem string
					LineNumber                       int
				}
			}
			if err := json.Unmarshal(row.Native, &native); err != nil {
				t.Fatal(err)
			}
			for name := range row.Triggers {
				want := ""
				for _, failure := range native.Failures {
					if failure.ComponentType == "ApexTrigger" && failure.FullName == name {
						want = failure.Problem
					}
				}
				entry, excluded := gate.classEntry[strings.ToLower(name)]
				if (want != "") != excluded {
					t.Fatalf("native trigger rejection <%s>; excluded=%t", want, excluded)
				}
				if excluded && gate.excluded[entry].Message != want {
					t.Fatalf("native trigger <%s>; Glade <%s>", want, gate.excluded[entry].Message)
				}
			}
			// The owned gate must keep errors local to source units.
			if gate.fellBack {
				t.Fatal("source error fell back to project-wide gate")
			}
		})
	}
}
