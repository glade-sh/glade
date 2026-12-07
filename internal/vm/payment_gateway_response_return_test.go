package vm

import (
	"fmt"
	"testing"
)

func TestPaymentGatewayResponseTypedNullReturnOverload(t *testing.T) {
	for _, response := range []string{"SaleResponse", "AuthorizationReversalResponse", "CaptureResponse"} {
		t.Run(response, func(t *testing.T) {
			source := fmt.Sprintf(`
				CommercePayments.GatewayResponse result() {
					CommercePayments.%[1]s response = null;
					return response;
				}
				String pick(CommercePayments.GatewayResponse response) { return 'gateway'; }
				String pick(CommercePayments.%[1]s response) { return 'concrete'; }
				System.assertEquals('gateway', pick(result()));
			`, response)
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := New(nil).Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
