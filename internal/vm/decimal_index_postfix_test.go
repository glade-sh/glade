package vm

import (
	"errors"
	"regexp"
	"strconv"
	"testing"
)

func TestDecimalIndexPostfixTestMethod(t *testing.T) {
	diagnostic := regexp.MustCompile(`^Internal Salesforce Error: [0-9]+-[0-9]+ (\(1451946182\) \(1451946182\)|\(-224041831\) \(-224041831\))$`)
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		for _, tc := range []struct {
			name, body string
			fault      bool
		}{
			{"consumed", `Decimal old = amounts[0]++; System.debug(old);`, true},
			{"statement", `amounts[0]++; System.assertEquals(3, amounts[0]);`, false},
			{"scalar", `Decimal value = amounts[0]; Decimal old = value++; System.assertEquals(2, old); System.assertEquals(3, value);`, false},
			{"bounds", `try { Decimal old = amounts[-1]++; System.assert(false); } catch (ListException ex) { System.assertEquals('List index out of bounds: -1', ex.getMessage()); }`, false},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				result, err := runDecimalPostfixTest(t, api, tc.body)
				if tc.fault {
					var fault *RuntimeError
					if !errors.As(err, &fault) || !fault.PlatformFault || fault.ExceptionMessage() != "Internal Salesforce Error" || len(result.Debug) != 0 {
						t.Fatalf("got error %v and debug %v, want platform fault before logging", err, result.Debug)
					}
					if fault.ReportsPlatformFaultType() || !diagnostic.MatchString(fault.Message) {
						t.Fatalf("named test diagnostic = %v, want untyped fault matching %s", fault, diagnostic)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func runDecimalPostfixTest(t *testing.T, api, body string) (Result, error) {
	t.Helper()
	body = "List<Decimal> amounts = new List<Decimal>{2};" + body
	program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	method := Method{Name: "AmountTest.check", ClassName: "AmountTest", IsStatic: true, Modifiers: []string{"IsTest"}, APIVersion: api, Program: program}
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "AmountTest", IsTest: true, APIVersion: api, Methods: map[string]Method{"check": method}}); err != nil {
		t.Fatal(err)
	}
	invoke, err := CompileAnonymous("check();")
	if err != nil {
		t.Fatal(err)
	}
	machine.EnableTestContext()
	return machine.ExecuteTestInClass(invoke, method.ClassName)
}
