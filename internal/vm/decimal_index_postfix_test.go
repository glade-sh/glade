package vm

import (
	"errors"
	"testing"
)

func TestDecimalIndexPostfixTestMethod(t *testing.T) {
	for _, api := range []string{"50.0", "59.0", "60.0", "68.0"} {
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
				body := "List<Decimal> amounts = new List<Decimal>{2};" + tc.body
				program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				machine.EnableTestContext()
				method := Method{Name: "AmountTest.check", ClassName: "AmountTest", IsStatic: true, Modifiers: []string{"IsTest"}, APIVersion: api, Program: program}
				if err := machine.RegisterClass(Class{Name: "AmountTest", IsTest: true, APIVersion: api, Methods: map[string]Method{"check": method}}); err != nil {
					t.Fatal(err)
				}
				result := &Result{}
				_, err = machine.callMethod(method, nil, result)
				if tc.fault {
					var fault *RuntimeError
					if !errors.As(err, &fault) || !fault.PlatformFault || fault.ExceptionMessage() != "Internal Salesforce Error" || len(result.Debug) != 0 {
						t.Fatalf("got error %v and debug %v, want platform fault before logging", err, result.Debug)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
