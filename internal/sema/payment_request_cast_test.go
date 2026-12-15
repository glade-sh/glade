package sema

import (
	"testing"
)

// The alias and reverse cast are covered by SALECAST_T and REVCAST_T.
// The explicit upcast keeps the base hierarchy until native captures cover it.
func TestPaymentRequestExplicitUpcast(t *testing.T) {
	for requestType, args := range map[string]string{
		"SaleRequest":                  "amount",
		"AuthorizationReversalRequest": "amount, 'ref'",
	} {
		t.Run(requestType, func(t *testing.T) {
			const gateway = "commercepayments.PaymentGatewayRequest"
			concrete := "commercepayments." + requestType
			body := "Double amount = 5.0; " + concrete + " request = new " + concrete + "(" + args + "); "
			for _, cast := range []bool{false, true} {
				expr := "request"
				if cast {
					expr = "(" + gateway + ") request"
				}
				source := "@IsTest private class Probe { @IsTest static void run() { " +
					body + gateway + " alias = " + expr + "; " + concrete + " back = (" + concrete + ") alias; } }"
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "67.0")
				if result.HasErrors() != cast || cast && !resultDiagnosticsContain(result, "cast is incompatible with its operand") {
					t.Errorf("explicit cast %t, diagnostics = %v", cast, result.Diagnostics)
				}
			}
		})
	}
}
