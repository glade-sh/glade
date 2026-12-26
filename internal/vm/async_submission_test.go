package vm

import (
	"errors"
	"reflect"
	"testing"
)

// The future method of a test works on the list of its caller, also with what the
// caller changes between the call and Test.stopTest. A future outside of a test
// gets a copy (TestFutureOutsideATestCopiesItsArgumentsOnce).
//
// NATIVE internal/apextest/testdata/conformance/job_state_at_enqueue/org.tsv JobT.future istest 50.0, 62.0, 67.0, 68.0
func TestFutureOfATestReadsTheListOfItsCaller(t *testing.T) {
	machine := New(nil)
	machine.EnableTestContext()
	body, err := CompileAnonymous("System.assertEquals('after', values[0]); System.debug(values[0]);")
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{Name: "FutureWorker", Methods: map[string]Method{
		"read": {Name: "FutureWorker.read", ClassName: "FutureWorker", IsStatic: true, Modifiers: []string{"future"}, Params: []Param{{Name: "values", Type: "List<String>"}}, Program: body},
	}}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
		Test.startTest();
		List<String> values = new List<String>{'before'};
		FutureWorker.read(values);
		values[0] = 'after';
		Test.stopTest();
		System.assertEquals('after', values[0]);
	`)
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Debug, []string{"after"}) {
		t.Fatalf("future output = %v, want [after]", result.Debug)
	}
}

// async_limit_messages a_getters_b/f and a_enq2_f, API 62 and 67.
func TestAsyncQueueableLimitAccounting(t *testing.T) {
	for _, tc := range []struct {
		kind string
		mode LimitMode
	}{
		{"BatchApex", LimitModeStrict},
		{"Future", LimitModePermissive},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			machine := New(nil)
			machine.SetLimitMode(tc.mode)
			machine.currentAsyncKind = tc.kind
			cap, ok := machine.limitValue("getLimitQueueableJobs")
			if !ok || cap.Kind != ValueInt || cap.Int != 1 {
				t.Fatalf("queueable cap = %v, want 1", cap)
			}
			args := []Value{Object("Worker")}
			if _, err := machine.enqueueJob(args, &Result{}); err != nil {
				t.Fatalf("first enqueue: %v", err)
			}
			_, err := machine.enqueueJob(args, &Result{})
			if tc.mode == LimitModeStrict {
				var fault *RuntimeError
				if !errors.As(err, &fault) || fault.Type != "System.LimitException" || fault.Message != "Too many queueable jobs added to the queue: 2" {
					t.Errorf("second enqueue = %v, want native queueable limit exception", err)
				}
			} else if err != nil {
				t.Fatalf("second enqueue: %v", err)
			}
			want := []LimitViolation{{Name: "queueableJobs", Used: 2, Limit: 1}}
			if !reflect.DeepEqual(machine.limitViolations, want) {
				t.Errorf("violations = %v, want %v", machine.limitViolations, want)
			}
		})
	}
}
