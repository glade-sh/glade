package vm

import (
	"errors"
	"strconv"
	"testing"
)

func TestStrictHeapEntryPrices(t *testing.T) {
	invoke, err := CompileAnonymousWithOptions("HeapEntryTest.probe();", CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	probes := `
Integer first = 0, second = 0, third = 0;
first = Limits.getHeapSize();
second = Limits.getHeapSize();
third = Limits.getHeapSize();
System.assertEquals(24, first);
System.assertEquals(first, second);
System.assertEquals(first, third);
`
	for _, tc := range []struct {
		name, source, wantError string
		cap, wantHeap           int
	}{
		{name: "overwritten probes", source: probes, cap: 24, wantHeap: 24},
		{name: "discarded probe over cap", source: "Integer pad = 0; Limits.getHeapSize();", cap: 8, wantError: "Too many heapSize: 12 out of 8", wantHeap: 12},
		{name: "first Long at cap", source: "Long value = 456L;", cap: 16, wantHeap: 16},
		{name: "first Long over cap", source: "Long value = 456L;", cap: 14, wantError: "Too many heapSize: 16 out of 14", wantHeap: 16},
		{
			name: "assigned and cleared Long", source: `
Integer scratch = 0;
Long value;
value = 456L;
value = null;
scratch = Limits.getHeapSize();
System.assertEquals(12, scratch);
`, cap: 24, wantHeap: 12,
		},
		{name: "empty record", source: "Account row = new Account();", cap: 4, wantHeap: 4},
		{name: "record field over cap", source: "Integer pad = 0; Account row = new Account(); row.Name = 'abc';", cap: 18, wantError: "Too many heapSize: 23 out of 18", wantHeap: 23},
		{name: "updated record", source: "Integer pad = 0; Account row = new Account(); row.Name = 'abc'; row.Name = null;", cap: 23, wantHeap: 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			for _, route := range []string{"anonymous", "saved"} {
				for _, fullWalk := range []bool{false, true} {
					t.Run(route+"/fullWalk="+strconv.FormatBool(fullWalk), func(t *testing.T) {
						previous := heapStatementPlansOff
						heapStatementPlansOff = fullWalk
						defer func() { heapStatementPlansOff = previous }()
						machine := New(nil)
						org := testDataOrg()
						machine.SetOrg(&org)
						machine.SetLimitMode(LimitModeStrict)
						caps := defaultLimitCaps()
						caps.HeapSize = tc.cap
						machine.SetLimitCaps(caps)
						var result Result
						var err error
						if route == "saved" {
							machine.EnableTestContext()
							if err := machine.RegisterMethod(Method{
								Name:       "HeapEntryTest.probe",
								ClassName:  "HeapEntryTest",
								IsStatic:   true,
								ReturnType: "void",
								APIVersion: "62.0",
								Program:    program,
							}); err != nil {
								t.Fatal(err)
							}
							result, err = machine.ExecuteTestInClass(invoke, "HeapEntryTest")
						} else {
							result, err = machine.Execute(program)
						}
						// A successful saved entry returns to the runner's scope,
						// which checks the heap again without the method's locals.
						checkStrictHeapEntryResult(t, result, err, tc.wantHeap, tc.wantError, route == "anonymous" || tc.wantError != "")
						if !fullWalk && tc.name == "updated record" && machine.heapCheck.priced == 0 && !HeapBoundSkipsForTest() {
							t.Error("record probe never used the incremental heap check")
						}
					})
				}
			}
		})
	}
}

func checkStrictHeapEntryResult(t *testing.T, result Result, err error, wantHeap int, wantError string, checkHeap bool) {
	t.Helper()
	if wantError == "" {
		if err != nil {
			t.Fatal(err)
		}
	} else {
		var problem *RuntimeError
		if !errors.As(err, &problem) || problem.Type != "System.LimitException" || problem.Message != wantError {
			t.Errorf("got %v, want LimitException %q", err, wantError)
		}
	}
	if checkHeap && result.Limits.HeapSize != wantHeap {
		t.Errorf("heap = %d, want %d", result.Limits.HeapSize, wantHeap)
	}
}
