package vm

import (
	"errors"
	"regexp"
	"testing"
)

func TestFinalListIntegerPostfixResult(t *testing.T) {
	// The cause number differs between native runs of the same increment.
	diagnostic := regexp.MustCompile(`^Internal Salesforce Error: [0-9]+-[0-9]+ (?:\(-224041831\) \(-224041831\)|\(1451946182\) \(1451946182\))$`)
	for _, api := range []string{"50.0", "68.0"} {
		for _, tc := range []struct {
			name  string
			body  string
			fault bool
		}{
			{"consumed", `try { Integer old = values[0]++; } catch (Exception e) { System.assert(false, 'caught'); }`, true},
			{"decrement", `Integer old = values[0]--;`, true},
			{"selected", `Integer old = true ? (values[0]++) : 0;`, true},
			{"discarded", `values[0]++; System.assertEquals(2, values[0]);`, false},
			{"unevaluated", `Integer old = false ? (values[0]++) : 0; System.assertEquals(0, old); System.assertEquals(1, values[0]);`, false},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				program, err := CompileAnonymousWithOptions("final List<Integer> values = new List<Integer>{1};"+tc.body, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				machine.EnableTestContext()
				_, err = machine.Execute(program)
				if tc.fault {
					var fault *RuntimeError
					if !errors.As(err, &fault) || !fault.PlatformFault || fault.ReportsPlatformFaultType() || !diagnostic.MatchString(fault.Message) {
						t.Fatalf("consumed postfix result error = %v, want untyped platform fault matching %s", err, diagnostic)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
