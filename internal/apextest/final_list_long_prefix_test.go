package apextest

import (
	"errors"
	"regexp"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestFinalListLongPrefixResult(t *testing.T) {
	// The cause number differs between native runs of the same increment.
	diagnostic := regexp.MustCompile(`^Internal Salesforce Error: [0-9]+-[0-9]+ (?:\(-224041831\) \(-224041831\)|\(1451946182\) \(1451946182\))$`)
	for _, api := range nativeAPIs50Through68() {
		for _, tc := range []struct {
			name  string
			body  string
			fault bool
		}{
			{"consumed", `try { Long n = ++values[0]; } catch (Exception e) { System.assert(false, 'caught'); }`, true},
			{"selected", `Long n = true ? (++values[0]) : 0;`, true},
			{"discarded", `Integer i = 0; ++values[i]; System.assertEquals(2L, values[i]);`, false},
			{"unevaluated", `Long n = false ? (++values[0]) : 0; System.assertEquals(0L, n); System.assertEquals(1L, values[0]);`, false},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				const class = "PrefixTest"
				source := "@IsTest private class PrefixTest { @IsTest static void check() { final List<Long> values = new List<Long>{1};" + tc.body + "} }"
				index := finalCollectionIncrementIndex(t, api, map[string]string{class: source})
				cases := Discover(index, Options{SelectedClasses: []string{class}, SelectedMethod: "check"})
				if len(cases) != 1 {
					t.Fatalf("discovered %d saved tests, want 1", len(cases))
				}
				methods, methodErrors := compileTestMethodsForIndex(&index, cases)
				programs, programErrors := compileTestInvokePrograms(cases)
				key := testCaseKey(cases[0])
				if methodErrors[key] != nil || programErrors[key] != nil {
					t.Fatalf("saved test compile: %v %v", methodErrors[key], programErrors[key])
				}
				machine := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true}).newMachine()
				machine.EnableTestContext()
				if err := machine.RegisterMethod(methods[key]); err != nil {
					t.Fatal(err)
				}
				_, err := machine.ExecuteInClass(programs[key], class)
				if tc.fault {
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) || !fault.PlatformFault || fault.ReportsPlatformFaultType() || !diagnostic.MatchString(fault.Message) {
						t.Fatalf("got %v, want untyped platform fault matching %s", err, diagnostic)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
