package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestPaymentRequestAliasScope(t *testing.T) {
	for requestType, args := range map[string]string{
		"SaleRequest":                  "amount",
		"AuthorizationReversalRequest": "amount, 'ref'",
	} {
		t.Run(requestType, func(t *testing.T) {
			concrete := "commercepayments." + requestType
			alias := "commercepayments.PaymentGatewayRequest alias = request;"
			saved := "@IsTest private class Probe { " +
				"static void helper(" + concrete + " request) { " + alias + " } " +
				"@IsTest static void run() { Double amount = 5.0; helper(new " + concrete + "(" + args + ")); } }"
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": saved}, "67.0")
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA018") {
				t.Errorf("saved helper diagnostics = %v", result.Diagnostics)
			}

			local := "void helper(" + concrete + " request) { " + alias + " } helper(null);"
			result = AnalyzeAnonymous(typesys.Index{}, local, "67.0")
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA018") {
				t.Errorf("anonymous local method diagnostics = %v", result.Diagnostics)
			}

			topLevel := concrete + " request = null; " + alias
			result = AnalyzeAnonymous(typesys.Index{}, topLevel, "67.0")
			if result.HasErrors() {
				t.Errorf("anonymous top-level diagnostics = %v", result.Diagnostics)
			}
		})
	}
}
