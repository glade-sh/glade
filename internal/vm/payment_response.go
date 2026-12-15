package vm

import "strings"

// The sale response renders the same delegate at each level of its hierarchy.
// internal/apextest/testdata/conformance/g2p_payment_adapter_neighbors/org.tsv:382-438 (APIs 50-68).
func (vm *VM) saleResponseString(response Value) (string, bool) {
	if vm == nil || response.Kind != ValueObject || !strings.EqualFold(response.Type, "commercepayments.SaleResponse") {
		return "", false
	}
	if vm.paymentFlowCapturedInterface(response.Type) == "" {
		return "", false
	}
	decision, _ := objectFieldFold(response, "retryDecision")
	category, _ := objectFieldFold(response, "retryCategory")
	tokenResponse, _ := objectFieldFold(response, "paymentMethodTokenizationResponse")
	if decision.Text != "NonRetriable" && (decision.Kind != ValueNull || tokenResponse.Kind != ValueObject) {
		return "", false
	}
	if category.Kind != ValueNull && category.Text != "CardLimit" {
		return "", false
	}
	for name, field := range response.Fields {
		switch strings.ToLower(name) {
		case "retrydecision", "retrycategory", "paymentmethodtokenizationresponse":
		default:
			if field.Kind != ValueNull && field.Kind != "" {
				return "", false
			}
		}
	}

	decisionText := "null"
	if decision.Text == "NonRetriable" {
		decisionText = "NON_RETRIABLE(db=NO,api=NonRetriable)"
	}
	categoryText := "null"
	if category.Text == "CardLimit" {
		categoryText = "CARD_LIMIT(db=CL,api=CardLimit)"
	}
	gateway := "AbstractGatewayResponse [gatewayResultCode=null, gatewayDate=null, gatewayResultCodeDescription=null, " +
		"gatewayMessage=null, gatewayAvsCode=null, salesforceResultCodeInfo=null, retryCategory=" + categoryText +
		", async=false, retryDecision=" + decisionText + "]"
	transaction := "AbstractGatewayTxnResponse [gatewayReferenceNumber=null, gatewayReferenceDetails=null, amount=null, " +
		"salesforceMetadata=null, currencyIsoCode=null, abstractGatewayResponse=" + gateway + "]"
	delegate := "SaleGatewayResponse [paymentMethodResponse=" + tokenResponse.String() + ", status=null, toString()=" + transaction + "]"
	return "SaleResponse:[AbstractResponse.delegate=" + delegate + ", AbstractTransactionResponse.delegate=" + delegate + ", delegate=" + delegate + "]", true
}
