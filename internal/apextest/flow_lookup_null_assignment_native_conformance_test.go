package apextest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// flowLookupNullProbe copies a captured probe project, sets its API version
// and returns the route observations of one anonymous or @IsTest run.
// flowAPI=false leaves the flow files at their committed API version, the way
// the per-version class deployments of the capture did.
func flowLookupNullProbe(t *testing.T, projectDir, api, context string, flowAPI bool, testClass, testMethod, anonymous string) map[string]string {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(projectDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(projectDir, path)
		if err != nil {
			return err
		}
		if flowAPI || strings.HasSuffix(rel, ".cls-meta.xml") || strings.HasSuffix(rel, ".trigger-meta.xml") {
			source = []byte(strings.ReplaceAll(string(source), "62.0", api))
		}
		writeFile(t, filepath.Join(root, rel), string(source))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	var message string
	if context == "istest" {
		run := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: testMethod, NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("unexpected selection: %+v", run.Summary())
		}
		result := run.Suites[0].Cases[0]
		if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
			t.Fatalf("missing observation assertion: %+v; problem=%+v", result, result.Problem)
		}
		message = result.Problem.Message
	} else {
		analysis := sema.AnalyzeAnonymous(index, anonymous, api)
		program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
		if err != nil || analysis.HasErrors() {
			t.Fatalf("anonymous compile: %v %v", err, analysis.Diagnostics)
		}
		org := orgFromIndex(index)
		org.APIVersion = api
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		triggers, failures := compileProjectTriggers(index)
		if len(failures) != 0 {
			t.Fatalf("compile triggers: %v", failures)
		}
		for _, trigger := range triggers {
			if err := runner.base.RegisterTrigger(trigger); err != nil {
				t.Fatal(err)
			}
		}
		_, err = runner.newMachine().Execute(program)
		var runtimeErr *vm.RuntimeError
		if !errors.As(err, &runtimeErr) || !strings.HasSuffix(runtimeErr.Type, "AssertException") {
			t.Fatalf("missing observation assertion: %v", err)
		}
		message = runtimeErr.ExceptionMessage()
	}
	_, payload, ok := strings.Cut(message, "OBS|")
	var got map[string]string
	if !ok || json.Unmarshal([]byte(payload), &got) != nil {
		t.Fatalf("invalid observation: %s", message)
	}
	return got
}

// flowLookupNullCaptureRow is one capture row and its route observations.
type flowLookupNullCaptureRow struct {
	line         int
	api, context string
	want         map[string]string
}

// flowLookupNullCaptureRows reads a capture table (id, api, route, compiled,
// success, outcome, ...).
func flowLookupNullCaptureRows(t *testing.T, path string) []flowLookupNullCaptureRow {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if !strings.HasPrefix(lines[0], "id\tapi\troute\tcompiled\tsuccess\toutcome\t") {
		t.Fatalf("unexpected capture header: %s", lines[0])
	}
	var rows []flowLookupNullCaptureRow
	for index, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) < 6 || !strings.EqualFold(fields[3], "true") {
			t.Fatalf("%s:%d did not compile natively", path, index+2)
		}
		_, payload, ok := strings.Cut(fields[5], "OBS|")
		row := flowLookupNullCaptureRow{line: index + 2, api: fields[1], context: fields[2]}
		if !ok || json.Unmarshal([]byte(payload), &row.want) != nil {
			t.Fatalf("%s:%d has no observation", path, index+2)
		}
		rows = append(rows, row)
	}
	return rows
}

func flowLookupNullCompare(t *testing.T, cite string, want, got map[string]string) {
	t.Helper()
	for route, expected := range want {
		if actual, present := got[route]; !present || actual != expected {
			t.Errorf("NATIVE flow-lookup-null-assignment %s %s: native=%q; Glade=%q present=%t", cite, route, expected, actual, present)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%s: route count=%d, want %d", cite, len(got), len(want))
	}
}

func flowLookupNullLookupRoutes(routes map[string]string) map[string]string {
	selected := map[string]string{}
	for route, value := range routes {
		if strings.Contains(route, "/Lookup") {
			selected[route] = value
		}
	}
	return selected
}

// A null record variable assigned to an automatically stored first-record Get
// Records output: the interview completes and the output reads null. The nine
// Lookup routes are createInterview, Flow.Interview.<Name> and the invocable
// flow action, each direct and from an Apex trigger on insert and update. The
// Record routes of the same probe are another behavior and are not compared.
func TestFlowLookupNullAssignmentNativeConformance(t *testing.T) {
	const precedence = "testdata/conformance/flow_subflow_scalar_precedence"
	const directory = "testdata/conformance/flow_lookup_null_assignment"
	const probe = "System.assert(false,'OBS|'+JSON.serialize(BindingProbe.observe()));"
	// Class, trigger and flow all at the row's API.
	for _, api := range []string{"62.0", "67.0"} {
		for _, context := range []string{"anonymous", "istest"} {
			path := filepath.Join(precedence, "native", "api"+strings.TrimSuffix(api, ".0"), context, "org.tsv")
			t.Run("flow-and-class/"+api+"/"+context, func(t *testing.T) {
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				want := map[string]string{}
				for _, row := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
					route, value, _ := strings.Cut(row, "\t")
					var observation string
					if err := json.Unmarshal([]byte(value), &observation); err != nil {
						t.Fatal(err)
					}
					want[route] = observation
				}
				want = flowLookupNullLookupRoutes(want)
				if len(want) != 9 {
					t.Fatalf("native Lookup routes=%d, want 9", len(want))
				}
				got := flowLookupNullProbe(t, filepath.Join(precedence, "project"), api, context, true, "BindingProbeTest", "observeScalarPrecedence", probe)
				flowLookupNullCompare(t, fmt.Sprintf("%s:2,4,6,8,9,12,13,16,17 %s %s", path, context, api), want, flowLookupNullLookupRoutes(got))
			})
		}
	}
	// Class and trigger at the row's API; the flow stays at API 62.0.
	path := filepath.Join(directory, "class_api", "org.tsv")
	rows := flowLookupNullCaptureRows(t, path)
	if len(rows) != 14 {
		t.Fatalf("class API rows=%d, want 14", len(rows))
	}
	for _, row := range rows {
		t.Run("class/"+row.api+"/"+row.context, func(t *testing.T) {
			want := flowLookupNullLookupRoutes(row.want)
			if len(want) != 9 {
				t.Fatalf("native Lookup routes=%d, want 9", len(want))
			}
			got := flowLookupNullProbe(t, filepath.Join(precedence, "project"), row.api, row.context, false, "BindingProbeTest", "observeScalarPrecedence", probe)
			flowLookupNullCompare(t, fmt.Sprintf("%s:%d %s %s", path, row.line, row.context, row.api), want, flowLookupNullLookupRoutes(got))
		})
	}
}

// The axis matrix of the same assignment: flow API 50.0-68.0 crossed with an
// explicit null, an omitted input, the invocable action and a Get Records
// without a match; a typed null and an omitted input through
// Flow.Interview.<Name>; with, without and inherited sharing callers; an Apex
// trigger over 1, 2 and 3 rows on insert and update; a Get Records element
// that runs again in a loop; and, in @IsTest only, runAs and @future callers.
// Every route of every row is compared.
func TestFlowLookupNullAssignmentAxesNativeConformance(t *testing.T) {
	const directory = "testdata/conformance/flow_lookup_null_assignment/axes"
	anonymous, err := os.ReadFile(filepath.Join(directory, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "org.tsv")
	rows := flowLookupNullCaptureRows(t, path)
	if len(rows) != 38 {
		t.Fatalf("axis rows=%d, want 38", len(rows))
	}
	for _, row := range rows {
		t.Run(row.api+"/"+row.context, func(t *testing.T) {
			routes := map[string]int{"istest": 45, "anonymous": 42}[row.context]
			if len(row.want) != routes || row.want["loop/2"] != "record" || row.want["flowapi/50/null"] != "null" {
				t.Fatalf("incomplete native row %s:%d", path, row.line)
			}
			got := flowLookupNullProbe(t, filepath.Join(directory, "project"), row.api, row.context, false, "NcProbeTest", "observeNullClear", string(anonymous))
			flowLookupNullCompare(t, fmt.Sprintf("%s:%d %s %s", path, row.line, row.context, row.api), row.want, got)
		})
	}
}
