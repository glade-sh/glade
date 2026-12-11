package vm

import (
	"fmt"
	"strings"
	"testing"
)

// internal/apextest/testdata/conformance/g2p_payment_adapter_neighbors/org.tsv:382-419
// captures the first write. Lines 420-438 capture both values after the second.
func TestSaleResponseRetrySetters(t *testing.T) {
	const source = `
		CommercePayments.SaleResponse response = new CommercePayments.SaleResponse();
		CommercePayments.RetryDecision decision = CommercePayments.RetryDecision.NonRetriable;
		response.setRetryDecision(decision);
		String display = response.toString();
		System.assertEquals(display, String.valueOf(response));
		System.assert(display.contains('retryCategory=null, async=false, retryDecision=NON_RETRIABLE(db=NO,api=NonRetriable)'));
		CommercePayments.RetryCategory category = CommercePayments.RetryCategory.values()[0];
		response.setRetryCategory(category);
		String afterCategory = String.valueOf(response);
		System.assert(afterCategory.contains('retryDecision=NON_RETRIABLE(db=NO,api=NonRetriable)'));
		System.assert(afterCategory.contains('retryCategory=CARD_LIMIT(db=CL,api=CardLimit), async=false'));
	`
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			response := machine.Globals["response"]
			for field, local := range map[string]string{"retryDecision": "decision", "retryCategory": "category"} {
				want := machine.Globals[local]
				_, got, ok := objectFieldValue(response, field)
				if !ok || want.Kind != ValueObject || got.Type != want.Type || !got.Equal(want) {
					t.Errorf("%s = %v (%s), want %v (%s)", field, got, got.Type, want, want.Type)
				}
			}
		})
	}
}

func TestSaleResponseRendersTokenizationResponse(t *testing.T) {
	const source = `
		CommercePayments.SaleResponse response = new CommercePayments.SaleResponse();
		CommercePayments.PaymentMethodTokenizationResponse tokenResponse = new CommercePayments.PaymentMethodTokenizationResponse();
		tokenResponse.setBankName('example bank');
		response.setPaymentMethodTokenizationResponse(tokenResponse);
		String display = response.toString();
		String converted = String.valueOf(response);
	`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	want := "paymentMethodResponse=" + machine.Globals["tokenResponse"].String()
	for _, name := range []string{"display", "converted"} {
		if got := machine.Globals[name].Text; strings.Count(got, want) != 3 {
			t.Errorf("%s should include %q in all three delegates, got %s", name, want, got)
		}
	}
}
