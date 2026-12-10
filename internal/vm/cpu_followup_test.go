package vm

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/testutil"
)

// Compare the limit exception at every captured API, including the original evidence at 62 and 67.
func TestCPUFollowupExhaustionMessage(t *testing.T) {
	for _, api := range testutil.NativeCaptureAPIs() {
		t.Run(api, func(t *testing.T) {
			dir := "api" + strings.TrimSuffix(api, ".0")
			read := func(path string) [][]string {
				t.Helper()
				f, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				r := csv.NewReader(f)
				r.Comma = '\t'
				rows, err := r.ReadAll()
				if err != nil || len(rows) != 7 {
					t.Fatalf("invalid CPU observations: %s", path)
				}
				return rows
			}
			const root = "testdata/conformance/cpu_time/native"
			rows := read(filepath.Join(root, "versioned", dir, "org.tsv"))
			if strings.Join(rows[0], "\t") != "api\tid\troute\tresult\tvalue1\tvalue2\tvalue3" || rows[6][0] != api || rows[6][1] != "exhaustion" || rows[6][2] != "anonymous" {
				t.Fatalf("missing CPU exhaustion at %s", api)
			}
			expected := rows[6][4]
			if api == "62.0" || api == "67.0" {
				original := read(filepath.Join(root, dir, "org.tsv"))
				if original[6][3] != expected {
					t.Fatalf("native exhaustion message changed: %s", api)
				}
			}
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			machine.cpuBudgetUsed = machine.limitCaps.CPUTimeMS * cpuBudgetUnitsPerMillisecond
			err := machine.incrementCPUBudget(cpuBudgetUnitsPerMillisecond)
			var limitErr *RuntimeError
			if !errors.As(err, &limitErr) || limitErr.Message != expected {
				t.Fatalf("CPU exhaustion = %v, want message %q", err, expected)
			}
		})
	}
}

// Bare anonymous futures run inline in the caller's CPU window locally.
func TestCPUFollowupBareFutureSharesBudget(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			body, err := CompileAnonymousWithOptions(`System.assertEquals(10000, Limits.getLimitCpuTime()); System.assert(Limits.getCpuTime() >= 20); System.debug('future ran');`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			err = machine.RegisterClass(Class{Name: "CpuFuture", Methods: map[string]Method{"run": {Name: "CpuFuture.run", ClassName: "CpuFuture", ReturnType: "void", IsStatic: true, Modifiers: []string{"future"}, Program: body}}})
			if err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(`Integer until = Limits.getCpuTime() + 20; while (Limits.getCpuTime() < until) {} CpuFuture.run();`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil || len(result.Debug) != 1 {
				t.Fatalf("inline future: %v, debug=%v", err, result.Debug)
			}
		})
	}
}

func TestCPUFollowupFarFutureScheduleDoesNotDrain(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			body, err := CompileAnonymousWithOptions(`System.debug('unexpected schedule');`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			err = machine.RegisterClass(Class{Name: "CpuSchedule", Interfaces: []string{"Schedulable"}, Methods: map[string]Method{"execute": {Name: "CpuSchedule.execute", ClassName: "CpuSchedule", ReturnType: "void", Params: []Param{{Name: "context", Type: "SchedulableContext"}}, Program: body}}})
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`System.schedule('cpu', '0 0 0 1 1 ? 2099', new CpuSchedule());`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err == nil {
				err = machine.DrainAsync(&result)
			}
			if err != nil || len(result.Debug) != 0 {
				t.Fatalf("future schedule drained: %v, debug=%v", err, result.Debug)
			}
		})
	}
}

func TestCPUFollowupMessageAcrossLocalCaps(t *testing.T) {
	for _, cap := range []int{2, 40, 10000} {
		machine := New(nil)
		machine.SetLimitMode(LimitModeStrict)
		caps := defaultLimitCaps()
		caps.CPUTimeMS = cap
		machine.SetLimitCaps(caps)
		err := machine.incrementCPUBudget((cap + 1) * cpuBudgetUnitsPerMillisecond)
		var limitErr *RuntimeError
		if !errors.As(err, &limitErr) || limitErr.Type != "System.LimitException" || limitErr.Message != "Apex CPU time limit exceeded" {
			t.Fatalf("cap %d: %v", cap, err)
		}
	}
	// Explicit local caps keep the generic text for every other governor.
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	machine.SetLimitCaps(defaultLimitCaps())
	err := machine.checkLimit("dmlRows", 3, 2)
	var limitErr *RuntimeError
	if !errors.As(err, &limitErr) || limitErr.Message != "Too many dmlRows: 3 out of 2" {
		t.Fatalf("other governor message changed: %v", err)
	}
	// NATIVE Queueable CPU text async_limit_messages/org.tsv:34 anonymous 62.0
	// NATIVE Queueable CPU text async_limit_messages/org.tsv:35 anonymous 67.0
	// NATIVE future CPU text async_limit_messages/org.tsv:56 anonymous 62.0
	// NATIVE future CPU text async_limit_messages/org.tsv:57 anonymous 67.0
	// Batch has no row and keeps the generic text.
	for kind, want := range map[string]string{
		"Queueable": "Apex CPU time limit exceeded",
		"Future":    "Apex CPU time limit exceeded",
		"BatchApex": "Too many cpuTime: 60001 out of 60000",
	} {
		machine = New(nil)
		machine.SetLimitMode(LimitModeStrict)
		machine.currentAsyncKind = kind
		err = machine.checkLimit("cpuTime", 60001, 60000)
		if !errors.As(err, &limitErr) || limitErr.Message != want {
			t.Fatalf("%s CPU message: %v, want %q", kind, err, want)
		}
	}
	// NATIVE DML rows text limits_dml_row_edges/org.tsv:7 anonymous 62.0
	// NATIVE DML rows text limits_dml_row_edges/org.tsv:9 anonymous 67.0
	machine = New(nil)
	machine.SetLimitMode(LimitModeStrict)
	err = machine.checkLimit("dmlRows", 10001, 10000)
	if !errors.As(err, &limitErr) || limitErr.Message != "Too many DML rows: 10001" {
		t.Fatalf("native DML rows message: %v", err)
	}
}

// The anonymous CPU probes submit real callbacks, then read the terminal job
// and its Account marker in a second transaction.
func TestCommittedAsyncCPUExhaustionNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/async_limit_messages"
	f, err := os.Open(fixture + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma, reader.FieldsPerRecord = '\t', 4
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := make(map[[2]string]string)
	for _, row := range rows {
		if row[2] == "anonymous" && (row[0] == "a_cpu_q" || row[0] == "a_cpu_f") {
			key := [2]string{row[0], row[1]}
			if _, exists := want[key]; exists {
				t.Fatalf("duplicate CPU row %v", key)
			}
			want[key] = row[3]
		}
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, tc := range []struct{ id, kind string }{{"a_cpu_q", "Queueable"}, {"a_cpu_f", "Future"}} {
			t.Run(api+"/"+tc.kind, func(t *testing.T) {
				expected, ok := want[[2]string{tc.id, api}]
				if !ok {
					t.Fatalf("missing %s %s anonymous in async_limit_messages/org.tsv", tc.id, api)
				}
				compile := func(source string) ir.Program {
					t.Helper()
					program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					return program
				}
				route := func(suffix string) ir.Program {
					t.Helper()
					body, err := os.ReadFile(fixture + "/sources/" + tc.id + "." + suffix + ".apex")
					if err != nil {
						t.Fatal(err)
					}
					return compile("String obs;\n" + strings.ReplaceAll(string(body), "__A__", strconv.Itoa(major)))
				}
				org := testDataOrg()
				org.APIVersion = api
				machine := New(nil)
				machine.SetOrg(&org)
				machine.SetLimitMode(LimitModeStrict)
				machine.EnableDeferredFutures()
				class := "AsyncProbe" + strconv.Itoa(major)
				mode := []Param{{Name: "mode", Type: "String"}}
				// A bounded loop reaches the same governor, and a missing debug
				// hook fails quickly. Successful completion writes the probe marker.
				callback := compile("Integer x = 0;\nwhile (x < 8) { x++; }\ninsert new Account(Name='AOBS-" + strings.TrimPrefix(tc.id, "a_") + "', Description='completed');")
				err := machine.RegisterClass(Class{
					Name: class, APIVersion: api, Interfaces: []string{"Queueable"},
					Constructors: []Method{{Name: class + ".<init>", ClassName: class, IsConstructor: true, Params: mode}},
					Methods: map[string]Method{
						"execute": {Name: class + ".execute", ClassName: class, APIVersion: api, ReturnType: "void", Params: []Param{{Name: "ctx", Type: "QueueableContext"}}, Program: callback},
						"fut":     {Name: class + ".fut", ClassName: class, APIVersion: api, ReturnType: "void", Params: mode, IsStatic: true, Modifiers: []string{"future"}, Program: callback},
					},
				})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(route("anonymous"))
				if err != nil {
					t.Fatal(err)
				}
				atBoundary := false
				machine.SetDebugHooks(DebugHooks{Breakpoints: []DebugBreakpoint{{Line: 2}}, OnPause: func(DebugPause) DebugAction {
					if !atBoundary && machine.currentAsyncKind == tc.kind {
						if !machine.limitCaps.nativeDefaults || machine.limitCaps.CPUTimeMS != 60000 {
							t.Fatalf("callback CPU cap = %d, native defaults = %t", machine.limitCaps.CPUTimeMS, machine.limitCaps.nativeDefaults)
						}
						machine.cpuBudgetUsed = (machine.limitCaps.CPUTimeMS+1)*cpuBudgetUnitsPerMillisecond - 1
						atBoundary = true
					}
					return DebugActionContinue
				}})
				if tc.kind == "Queueable" {
					err = machine.DrainCommittedAsync(&result, func() error { return nil })
					var fault *RuntimeError
					if !errors.As(err, &fault) || fault.Type != "System.LimitException" {
						t.Fatalf("committed Queueable: %v", err)
					}
				} else if ran, err := machine.DrainDeferredFutures(&result); err != nil || !ran {
					t.Fatalf("deferred future ran=%t: %v", ran, err)
				}
				if !atBoundary {
					t.Fatal("CPU callback did not reach its loop")
				}
				result, err = machine.Execute(route("post"))
				if err != nil {
					t.Fatal(err)
				}
				if got := result.Vars["obs"]; got.Kind != ValueString || got.Text != expected {
					t.Fatalf("%s %s anonymous: got %v, want native %q", tc.id, api, got, expected)
				}
			})
		}
	}
}
