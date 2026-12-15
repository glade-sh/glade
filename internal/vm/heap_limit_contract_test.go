package vm

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// heapGrowthProgram holds n distinct 100,001-character strings, as the HEAP2
// rows do, then asserts the heap passed the reported cap.
func heapGrowthProgram(t *testing.T, n int) ir.Program {
	t.Helper()
	program, err := CompileAnonymous(`
List<String> parts = new List<String>();
String chunk = 'x'.repeat(100000);
for (Integer i = 0; i < ` + strconv.Itoa(n) + `; i++) { parts.add(chunk + i); }
System.assert(Limits.getHeapSize() > Limits.getLimitHeapSize());
`)
	if err != nil {
		t.Fatal(err)
	}
	return program
}

// Native sync Apex reports a 10000000 heap cap but completed holding about
// 30 MB (HEAP2 HEAP-SR/SRE, HEAP3-L30A/T). Under the native default cap,
// strict mode records the violation without throwing below the threshold.
func TestStrictHeapLimitRecordsNativeDefaultCapViolation(t *testing.T) {
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	result, err := machine.Execute(heapGrowthProgram(t, 300))
	if err != nil {
		t.Fatalf("native default cap: %v", err)
	}
	violation := LimitViolation{}
	for _, item := range result.LimitViolations {
		if item.Name == "heapSize" {
			violation = item
		}
	}
	if violation.Limit != syncHeapLimit || violation.Used <= 29_000_000 || violation.Used > nativeHeapThreshold {
		t.Fatalf("native cap violations = %#v", result.LimitViolations)
	}
}

// Salesforce throws "Apex heap size too large: <heap>" once the heap first
// exceeds about 50 MiB, sync and async alike (HEAP3-L60A/T, HEAP3-Q60/Q100).
// Permissive mode never throws a LimitException.
func TestStrictHeapLimitThrowsNativeMessageAboveThreshold(t *testing.T) {
	program := heapGrowthProgram(t, 530)
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	_, err := machine.Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.LimitException" || !strings.HasPrefix(runtimeErr.Message, "Apex heap size too large: ") {
		t.Fatalf("strict: %v", err)
	}
	used, convErr := strconv.Atoi(strings.TrimPrefix(runtimeErr.Message, "Apex heap size too large: "))
	if convErr != nil || used <= nativeHeapThreshold || used > nativeHeapThreshold+200_000 {
		t.Fatalf("strict threw at %q, want the first allocation past %d", runtimeErr.Message, nativeHeapThreshold)
	}
	permissive := New(nil)
	if _, err := permissive.Execute(program); err != nil {
		t.Fatalf("permissive: %v", err)
	}
}

// An explicit cap is local and always throws in strict mode, including one
// equal to a native default (--limit-heap-size 10000000 or 25000000).
func TestStrictHeapLimitThrowsForExplicitCaps(t *testing.T) {
	for _, tc := range []struct {
		name     string
		heapSize int
		strings  int
	}{
		{"local 2MiB", 2 * 1024 * 1024, 30},
		{"explicit 10000000", syncHeapLimit, 110},
		{"explicit 25000000", asyncHeapLimit, 260},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			caps := defaultLimitCaps()
			caps.HeapSize = tc.heapSize
			machine.SetLimitCaps(caps)
			_, err := machine.Execute(heapGrowthProgram(t, tc.strings))
			if err == nil || !strings.Contains(err.Error(), "System.LimitException: Too many heapSize") || !strings.Contains(err.Error(), "out of "+strconv.Itoa(tc.heapSize)) {
				t.Fatalf("explicit cap %d: %v", tc.heapSize, err)
			}
		})
	}
}

func TestAnonymousEntryWithLocalHeapCap(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		cap        int
		wantError  string
	}{
		{"below", "", 7, "8 out of 7"},
		{"exact", "", 8, ""},
		{"above", "", 64, ""},
		{"while", "while (x < 0) {}", 8, ""},
		{"for", "for (Integer i = 0; i < 1; i++) { x = i; }", 16, ""},
		{"foreach", "for (Integer i : new List<Integer>{1}) { x = i; }", 16, ""},
		{"sample", "Limits.getHeapSize();", 8, "12 out of 8"},
		{"sample exact", "Limits.getHeapSize();", 12, ""},
		{"saved", "", 64, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions("Integer x = 1;"+tc.body, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			caps := defaultLimitCaps()
			caps.HeapSize = tc.cap
			machine.SetLimitCaps(caps)
			machine.SetLimitMode(LimitModeStrict)
			if tc.name == "saved" {
				class := Class{Name: "LocalCapTest", APIVersion: "62.0", IsTest: true}
				class.SetSavedHeapLineBytes(1)
				if err := machine.RegisterClass(class); err != nil {
					t.Fatal(err)
				}
				_, err = machine.ExecuteTestInClass(program, class.Name)
			} else {
				_, err = machine.Execute(program)
			}
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "Too many heapSize: "+tc.wantError) {
				t.Fatalf("got %v, want %s", err, tc.wantError)
			}
		})
	}
}

// Async entry keeps an explicit heap cap as configured: a Queueable, @future
// or Scheduled job under an explicit 10000000 cap throws past it instead of
// widening to the 25000000 async default.
func TestStrictHeapLimitKeepsExplicitCapsAcrossAsyncEntry(t *testing.T) {
	worker, err := CompileAnonymous(`
List<String> parts = new List<String>();
String chunk = 'x'.repeat(100000);
for (Integer i = 0; i < 110; i++) { parts.add(chunk + i); }
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, start string
		class       Class
	}{
		{"Queueable", "System.enqueueJob(new HeapWorker());", Class{Name: "HeapWorker", Interfaces: []string{"Queueable"}, Methods: map[string]Method{
			"execute": {Name: "HeapWorker.execute", ClassName: "HeapWorker", ReturnType: "void", Params: []Param{{Name: "context", Type: "QueueableContext"}}, Program: worker},
		}}},
		{"future", "HeapWorker.run();", Class{Name: "HeapWorker", Methods: map[string]Method{
			"run": {Name: "HeapWorker.run", ClassName: "HeapWorker", ReturnType: "void", IsStatic: true, Modifiers: []string{"future"}, Program: worker},
		}}},
		{"Scheduled", "System.schedule('heap', '0 0 0 1 1 ? 2099', new HeapWorker());", Class{Name: "HeapWorker", Interfaces: []string{"Schedulable"}, Methods: map[string]Method{
			"execute": {Name: "HeapWorker.execute", ClassName: "HeapWorker", ReturnType: "void", Params: []Param{{Name: "context", Type: "SchedulableContext"}}, Program: worker},
		}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymous("Test.startTest();\n" + tc.start + "\nTest.stopTest();\n")
			if err != nil {
				t.Fatal(err)
			}
			for _, explicit := range []bool{false, true} {
				machine := New(nil)
				org := testDataOrg()
				machine.SetOrg(&org)
				machine.EnableTestContext()
				machine.SetLimitMode(LimitModeStrict)
				if explicit {
					caps := defaultLimitCaps()
					caps.HeapSize = syncHeapLimit
					machine.SetLimitCaps(caps)
				}
				if err := machine.RegisterClass(tc.class); err != nil {
					t.Fatal(err)
				}
				_, err := machine.Execute(program)
				if !explicit {
					// The native default cap records about 11 MB without throwing.
					if err != nil {
						t.Fatalf("native default cap: %v", err)
					}
					continue
				}
				if err == nil || !strings.Contains(err.Error(), "Too many heapSize") || !strings.Contains(err.Error(), "out of 10000000") {
					t.Fatalf("explicit 10000000 cap: %v", err)
				}
			}
		})
	}
}

// NATIVE internal/apextest/testdata/conformance/heap_check_timing/org.tsv:236 istest 50.0
// NATIVE internal/apextest/testdata/conformance/heap_check_timing/org.tsv:283 anonymous 50.0
func TestStrictHeapLimitAbortsStaticReceiverInitialization(t *testing.T) {
	const api = "50.0"
	compile := func(source string) ir.Program {
		t.Helper()
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	initializer := compile(`
System.debug(LoggingLevel.ERROR, 'initializing');
List<String> values = new List<String>();
String chunk = 'x'.repeat(500000);
for (Integer i = 0; i < 110; i++) { values.add(chunk + i); }
System.debug(LoggingLevel.ERROR, 'finished');
`)
	read := compile("System.assertEquals(0, HeapReceiver.entries.size());")
	named := compile("HeapReceiverTest.read();")
	for _, route := range []string{"anonymous", "istest"} {
		t.Run(route, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			if err := machine.RegisterClass(Class{
				Name: "HeapReceiver", Access: "public", APIVersion: api,
				StaticFields: map[string]Field{
					"entries": {Name: "entries", Type: "List<String>", Access: "public", Static: true},
				},
				StaticInitializers: []Method{{
					Name: "HeapReceiver.<static_init>", ClassName: "HeapReceiver", APIVersion: api, IsStatic: true, Program: initializer,
				}},
			}); err != nil {
				t.Fatal(err)
			}
			var markers []string
			machine.SetDebugOutputSink(func(event DebugEvent) {
				markers = append(markers, event.Message)
			})
			var err error
			if route == "istest" {
				machine.EnableTestContext()
				if err := machine.RegisterClass(Class{
					Name: "HeapReceiverTest", APIVersion: api,
					Methods: map[string]Method{
						"read": {Name: "HeapReceiverTest.read", ClassName: "HeapReceiverTest", APIVersion: api, ReturnType: "void", IsStatic: true, Program: read},
					},
				}); err != nil {
					t.Fatal(err)
				}
				_, err = machine.ExecuteTestInClass(named, "HeapReceiverTest")
			} else {
				_, err = machine.Execute(read)
			}
			var fault *RuntimeError
			if !errors.As(err, &fault) || fault.Type != "System.LimitException" || !strings.HasPrefix(fault.Message, "Apex heap size too large: ") {
				t.Fatalf("heap exhaustion during receiver initialization: %v", err)
			}
			if len(markers) != 1 || markers[0] != "initializing" {
				t.Fatalf("initializer markers = %q, want exactly one initialization attempt", markers)
			}
		})
	}
}
