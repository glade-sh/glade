package typesys

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
)

// Payment DTO inheritance and interfaces from the named Apex observations
// and the documented gateway adapter request/response types. The native delegate
// is opaque; this catalog does not provide a local payment service.
var paymentPlatformSymbolOverlays = []StandardSymbolSpec{
	{Name: "commercepayments.PaymentGatewayAdapter", Kind: apexast.DeclarationInterface, ReplaceConstructors: true},
	{Name: "commercepayments.PaymentGatewayRequest", Kind: apexast.DeclarationInterface},
	{Name: "commercepayments.GatewayResponse", Kind: apexast.DeclarationInterface},
	{Name: "commercepayments.BaseRequest", Interfaces: []string{"commercepayments.PaymentGatewayRequest"}},
	{Name: "commercepayments.AuthorizationRequest", SuperClass: "commercepayments.BaseRequest"},
	{Name: "commercepayments.CaptureRequest", SuperClass: "commercepayments.BaseRequest"},
	{Name: "commercepayments.PostAuthorizationRequest", Interfaces: []string{"commercepayments.PaymentGatewayRequest"}},
	{Name: "commercepayments.PaymentMethodTokenizationRequest", Interfaces: []string{"commercepayments.PaymentGatewayRequest"}},
	{Name: "commercepayments.PaymentMethodTokenizationResponse", Interfaces: []string{"commercepayments.GatewayResponse"}},
	{Name: "commercepayments.RefundRequest", SuperClass: "commercepayments.BaseRequest"},
	{Name: "commercepayments.ReferencedRefundRequest", SuperClass: "commercepayments.RefundRequest"},
	{Name: "commercepayments.AuthorizationResponse", Interfaces: []string{"commercepayments.GatewayResponse"}},
	{Name: "commercepayments.CaptureResponse", Interfaces: []string{"commercepayments.GatewayResponse"}},
	{Name: "commercepayments.PostAuthorizationResponse", Interfaces: []string{"commercepayments.GatewayResponse"}},
	{Name: "commercepayments.ReferencedRefundResponse", Interfaces: []string{"commercepayments.GatewayResponse"}},
	{Name: "commercepayments.GatewayErrorResponse", Interfaces: []string{"commercepayments.GatewayResponse"}},
	{Name: "commercepayments.ReferencedRefundNotification", SuperClass: "commercepayments.BaseNotification"},
	{Name: "commercepayments.CaptureNotification", SuperClass: "commercepayments.BaseNotification"},
}

// PaymentFlowCapturedVersion reports whether the source API was captured for
// the scoped payment request and response behavior.
func PaymentFlowCapturedVersion(apiVersion string) bool {
	if strings.TrimSpace(apiVersion) == "" {
		return false
	}
	version, err := apexversion.PreserveSource(apiVersion)
	return err == nil && (version == "62.0" || version == "67.0")
}

// PaymentFlowCapturedInterface is limited to the 62.0 and 67.0 source
// versions observed in payment_flow_shapes. Callers must also gate the route.
func PaymentFlowCapturedInterface(typeName, apiVersion string) string {
	if !PaymentFlowCapturedVersion(apiVersion) {
		return ""
	}
	return PaymentAdapterInterface(typeName)
}

// PaymentAdapterInterface gives the sale and reversal types used by the
// Salesforce reference adapter their interface view during dispatch. Other
// operations on these types have separately captured compatibility rules.
func PaymentAdapterInterface(typeName string) string {
	switch strings.ToLower(strings.TrimSpace(typeName)) {
	case "commercepayments.salerequest", "commercepayments.authorizationreversalrequest":
		return "commercepayments.PaymentGatewayRequest"
	case "commercepayments.saleresponse", "commercepayments.authorizationreversalresponse":
		return "commercepayments.GatewayResponse"
	}
	return ""
}
