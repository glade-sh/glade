package apextest

import "testing"

func TestPaymentGatewayProviderRequiredNativeConformance(t *testing.T) {
	runTier2DMLNativeConformance(t, "nulls_order_product_diagnostics_lookup", "paymentgateway-provider-required",
		"force-app/main/default/classes", 4, "PaymentGatewayId")
}
