package vm

import (
	"errors"
	"strings"
	"testing"
)

// NATIVE anonymous request construction raises UnsupportedOperationException internal/apextest/testdata/conformance/g2p_payment_gate/org.tsv:13 anonymous 61.0
func TestPaymentRequestConstructorCapturedScope(t *testing.T) {
	requests := []string{
		"commercepayments.AuthorizationRequest(amount)",
		"commercepayments.CaptureRequest(amount, ref)",
		"commercepayments.SaleRequest(amount)",
		"commercepayments.ReferencedRefundRequest(amount, ref)",
		"commercepayments.AuthorizationReversalRequest(amount, ref)",
	}
	for _, api := range []string{"61.0", "62.0", "63.0", "67.0", "68.0"} {
		for _, route := range []string{"anonymous", "named", "test"} {
			for _, request := range requests {
				t.Run(api+"/"+route+"/"+request, func(t *testing.T) {
					machine := New(nil)
					requestType := strings.Split(request, "(")[0]
					body, err := CompileAnonymousWithOptions("Double amount=3.5; String ref='ref'; "+requestType+" request = new "+request+";", CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if route == "test" {
						machine.EnableTestContext()
					}
					if route == "named" {
						method := Method{Name: "PaymentCaller.run", ClassName: "PaymentCaller", APIVersion: api, IsStatic: true, ReturnType: "void", Access: "public", Program: body}
						if err := machine.RegisterClass(Class{Name: "PaymentCaller", APIVersion: api, Methods: map[string]Method{"run": method}}); err != nil {
							t.Fatal(err)
						}
						_, err = machine.CallStatic("PaymentCaller.run", nil)
					} else {
						_, err = machine.Execute(body)
					}
					if route == "anonymous" {
						requirePaymentOutsideTestError(t, err, requestType)
					} else if err != nil {
						t.Fatalf("unexpected constructor error on %s route: %v", route, err)
					}
				})
			}
		}
	}
}

func requirePaymentOutsideTestError(t *testing.T, err error, request string) {
	t.Helper()
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.TestExceptionType() != "System.UnsupportedOperationException" ||
		runtimeErr.ExceptionMessage() != request+" cannot be constructed directly outside of a test" {
		t.Fatalf("unexpected constructor error for %s: %v", request, err)
	}
}

// NATIVE a Double-argument constructor raises UnsupportedOperationException in an Object declaration internal/apextest/testdata/conformance/g2p_payment_gate/org.tsv:579 anonymous 62.0
// NATIVE a Double-argument constructor raises UnsupportedOperationException in an Object declaration internal/apextest/testdata/conformance/g2p_payment_gate/org.tsv:580 anonymous 67.0
func TestPaymentRequestRuntimeGuardByArgumentType(t *testing.T) {
	shapes := []struct {
		source        string
		wantException bool
	}{
		{"Object request = new commercepayments.SaleRequest(3.5);", false},
		{"Double amount=3.5; Object request = new commercepayments.SaleRequest(amount);", true},
		{"commercepayments.SaleRequest request = new commercepayments.SaleRequest(3.5);", false},
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range shapes {
			t.Run(api+"/"+tc.source, func(t *testing.T) {
				body, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = New(nil).Execute(body)
				if tc.wantException {
					requirePaymentOutsideTestError(t, err, "commercepayments.SaleRequest")
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestPaymentNotificationContextOverloadApplicability(t *testing.T) {
	for _, tc := range []struct {
		name, declaration, arg string
		applicable             bool
	}{
		{"null literal", "", "null", true},
		{"request null", "commercepayments.PaymentGatewayNotificationRequest req = null;", "req", true},
		{"map null", "Map<String,String> headers = null;", "headers", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.declaration + " try { new commercepayments.PaymentGatewayNotificationContext(" + tc.arg +
				"); } catch (System.UnsupportedOperationException e) { System.debug('caught'); }"
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			result, err := New(nil).Execute(program)
			if tc.applicable {
				if err != nil || len(result.Debug) != 1 || result.Debug[0] != "caught" {
					t.Fatalf("applicable overload: debug=%v err=%v", result.Debug, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "constructor expects") {
				t.Fatalf("expected constructor signature error, got %v", err)
			}
		})
	}
}
