package vm

import (
	"errors"
	"reflect"
	"testing"
)

func TestNativeBulkRowLimitThrowPoint(t *testing.T) {
	// The qrun, qlun and dr10002 native rows report the first rejected row,
	// even when the operation requests more than one row past the cap.
	for _, tc := range []struct {
		counter, getter, message string
		cap                      int
	}{
		{"queryRows", "getQueryRows", "Too many query rows: 50001", 50000},
		{"queryLocatorRows", "getQueryLocatorRows", "Too many query locator rows: 10001", 10000},
		{"dmlRows", "getDmlRows", "Too many DML rows: 10001", 10000},
	} {
		t.Run(tc.counter, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(LimitModeStrict)
			if err := machine.incrementLimit(tc.counter, tc.cap-1); err != nil {
				t.Fatal(err)
			}
			err := machine.incrementLimit(tc.counter, 3)
			var fault *RuntimeError
			if !errors.As(err, &fault) || fault.Type != "System.LimitException" || fault.Message != tc.message {
				t.Fatalf("error = %v, want System.LimitException: %s", err, tc.message)
			}
			got, ok := machine.limitValue(tc.getter)
			if !ok || got.Kind != ValueInt || got.Int != int64(tc.cap+1) {
				t.Errorf("Limits.%s() = %v, want %d", tc.getter, got, tc.cap+1)
			}
			want := []LimitViolation{{Name: tc.counter, Used: tc.cap + 1, Limit: tc.cap}}
			if !reflect.DeepEqual(machine.limitViolations, want) {
				t.Errorf("violations = %v, want %v", machine.limitViolations, want)
			}
		})
	}
}

func TestNativeQueueableJobLimitInStandaloneCallback(t *testing.T) {
	// async_limit_messages a_enq2_q at API 62/67 records the second
	// enqueue from an anonymous-submitted Queueable as a LimitException.
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	callback, err := CompileAnonymousWithOptions(`
		System.assertEquals(1, Limits.getLimitQueueableJobs());
		System.enqueueJob(new Worker());
		System.assertEquals(1, Limits.getQueueableJobs());
		try { System.enqueueJob(new Worker()); } catch (Exception e) {}
		System.assert(false, 'expected an uncatchable enqueue limit');
	`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{Name: "Worker", Interfaces: []string{"Queueable"}, Methods: map[string]Method{
		"execute": {Name: "Worker.execute", ClassName: "Worker", Params: []Param{{Name: "ctx", Type: "QueueableContext"}}, Program: callback},
	}}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymousWithOptions("System.enqueueJob(new Worker());", CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	err = machine.DrainCommittedAsync(&result, func() error { return nil })
	var fault *RuntimeError
	if !errors.As(err, &fault) || fault.Type != "System.LimitException" || fault.Message != "Too many queueable jobs added to the queue: 2" {
		t.Fatalf("drain error = %v, want the native queueable limit", err)
	}
}

func TestNativeFutureLimitThrowPointDuringTestBatchFinish(t *testing.T) {
	// async-ordering ao02/ao04 report the first future call as fatal in
	// Batch.finish during a test.
	machine := New(nil)
	machine.EnableTestContext()
	machine.currentAsyncKind = "BatchApex"
	machine.inBatchFinish = true
	_, err := machine.callMethodWithReceiver(Method{IsStatic: true, Modifiers: []string{"future"}}, Null, nil, &Result{})
	var fault *RuntimeError
	if !errors.As(err, &fault) || fault.Type != "System.LimitException" || fault.Message != "Too many future calls: 1" {
		t.Fatalf("error = %v, want the native future limit", err)
	}
	got, ok := machine.limitValue("getFutureCalls")
	if !ok || got.Kind != ValueInt || got.Int != 1 {
		t.Errorf("Limits.getFutureCalls() = %v, want 1", got)
	}
}

func TestNativeQueueableCapInDeferredFuture(t *testing.T) {
	// async_limit_messages a_getters_f reports a queueable cap of one in
	// deferred future callbacks at API 62/67.
	machine := New(nil)
	machine.SetLimitMode(LimitModeStrict)
	machine.EnableDeferredFutures()
	callback, err := CompileAnonymousWithOptions("System.debug(Limits.getLimitQueueableJobs());", CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	worker := Method{Name: "Worker.run", ClassName: "Worker", IsStatic: true, Modifiers: []string{"future"}, Program: callback}
	if err := machine.RegisterClass(Class{Name: "Worker", Methods: map[string]Method{"run": worker}}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymousWithOptions("Worker.run();", CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.DrainAsync(&result); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Debug, []string{"1"}) {
		t.Fatalf("future Limits.getLimitQueueableJobs() debug = %v, want [1]", result.Debug)
	}
}
