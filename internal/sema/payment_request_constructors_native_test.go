package sema

import (
	"fmt"
	"testing"
)

// R5G3-52 captures saved @IsTest classes at API 62.0 and 67.0.
func TestPaymentRequestConstructorNativeConformance(t *testing.T) {
	const assigned = `@IsTest
private class PaymentProbe {
    static Decimal decimalAmount() {
        return 3.25;
    }

    static void juniperPayment() {
        %[1]s request = new %[1]s(%[2]s);
    }

    @IsTest static void observe() {
        juniperPayment();
    }
}
`
	const returned = `@IsTest
private class PaymentProbe {
    @IsTest static void construct() {
        System.assertNotEquals(null, makeRequest());
    }

    private static %[1]s makeRequest() {
        return new %[1]s(quote()%[2]s);
    }

    private static %[3]s quote() {
        return 4.25;
    }
}
`

	cases := []struct {
		name       string
		request    string
		args       string
		amountType string
		wantArgs   string
		column     int
	}{
		{"assigned_capture", "CaptureRequest", "'ref', decimalAmount()", "", "String, Decimal", 51},
		{"assigned_authorization", "AuthorizationRequest", "decimalAmount()", "", "Decimal", 57},
		{"assigned_refund", "ReferencedRefundRequest", "decimalAmount(), 'ref'", "", "Decimal, String", 60},
		{"returned_authorization", "AuthorizationRequest", "", "Decimal", "Decimal", 16},
		{"returned_reversal", "AuthorizationReversalRequest", ", 'g3tail-ref'", "Decimal", "Decimal, String", 16},
		{"returned_capture", "CaptureRequest", ", 'g3tail-ref'", "Decimal", "Decimal, String", 16},
		{"returned_refund", "ReferencedRefundRequest", ", 'g3tail-ref'", "Decimal", "Decimal, String", 16},
		{"returned_sale", "SaleRequest", "", "Decimal", "Decimal", 16},
		{"returned_sale_double", "SaleRequest", "", "Double", "", 0},
	}

	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				request := "commercepayments." + tc.request
				var source string
				if tc.amountType == "" {
					source = fmt.Sprintf(assigned, request, tc.args)
				} else {
					source = fmt.Sprintf(returned, request, tc.args, tc.amountType)
				}

				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"PaymentProbe.cls": source}, api)
				if tc.wantArgs == "" {
					if result.HasErrors() {
						t.Fatalf("Double control should compile: %+v", result.Diagnostics)
					}
					return
				}

				want := "Constructor not defined: [" + request + "].<Constructor>(" + tc.wantArgs + ")"
				if len(result.Diagnostics) != 1 {
					t.Fatalf("diagnostics = %+v, want %q", result.Diagnostics, want)
				}
				d := result.Diagnostics[0]
				if !result.HasErrors() || d.NativeMessage != want || d.Range == nil ||
					d.Range.Start.Line != 8 || d.Range.Start.Column != tc.column {
					t.Fatalf("diagnostic = %+v, range = %+v, want %q at 8:%d", d, d.Range, want, tc.column)
				}
			})
		}
	}
}

// NATIVE internal/apextest/testdata/conformance/dependent_columns/org.tsv:287,347-348 deploy 50–68
// NATIVE internal/apextest/testdata/conformance/g2p_payment_anon/org.tsv:22-25 anonymous 50–68
func TestPaymentAmountOverloadInSavedCode(t *testing.T) {
	for _, api := range []string{"50.0", "51.0", "62.0", "65.0", "67.0", "68.0"} {
		for _, name := range []string{"AuthorizationRequest", "SaleRequest", "PostAuthorizationRequest", "CaptureRequest", "ReferencedRefundRequest", "AuthorizationReversalRequest"} {
			suffix, second := "", ""
			if name != "SaleRequest" && name != "AuthorizationRequest" && name != "PostAuthorizationRequest" {
				suffix = ", 'x'"
				second = ", String"
			}
			for _, arg := range []string{"7.25", "amount"} {
				source := "public class PaymentProbe { public static Object make(Decimal amount) { return new commercepayments." + name + "(" + arg + suffix + "); } }"
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"PaymentProbe.cls": source}, api)
				want := "Constructor not defined: [commercepayments." + name + "].<Constructor>(Decimal" + second + ")"
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != want {
					t.Errorf("%s %s: want %s, got %+v", api, arg, want, result.Diagnostics)
				}
			}
			if (api != "50.0" || name != "AuthorizationReversalRequest") && (name != "PostAuthorizationRequest" || api >= "54.0") {
				source := "public class PaymentProbe { public static Object make(Double amount) { return new commercepayments." + name + "(amount" + suffix + "); } }"
				if result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"PaymentProbe.cls": source}, api); result.HasErrors() {
					t.Errorf("%s %s Double: %+v", api, name, result.Diagnostics)
				}
			}
		}
	}
}
