package vm

import (
	"testing"
)

// R5G2-9 compares the error selected for each pair of lookup inputs.
func TestPaymentProbe9InvalidGatewayLookups(t *testing.T) {
	source := `
Id absentProvider15 = '0cJ000000008751';
Id absentProvider18 = '0cJ000000008751EAA';
Id wrongProvider15 = '001000000008751';
Id wrongProvider18 = '001000000008751AAA';
Id absentCredential = '0XA000000008751GAA';
List<PaymentGateway> rows = new List<PaymentGateway>{
    new PaymentGateway(MerchantCredentialId=absentCredential),
    new PaymentGateway(PaymentGatewayProviderId=null, MerchantCredentialId=absentCredential),
    new PaymentGateway(PaymentGatewayProviderId=absentProvider15),
    new PaymentGateway(PaymentGatewayProviderId=absentProvider18),
    new PaymentGateway(PaymentGatewayProviderId=wrongProvider15),
    new PaymentGateway(PaymentGatewayProviderId=wrongProvider18),
    new PaymentGateway(PaymentGatewayProviderId=absentProvider18, MerchantCredentialId=absentCredential),
    new PaymentGateway(PaymentGatewayProviderId=wrongProvider18, MerchantCredentialId=absentCredential)
};
for (Integer i=0; i<rows.size(); i++) {
    rows[i].PaymentGatewayName = 'Gateway';
    rows[i].Status = 'Active';
    Database.SaveResult result = Database.insert(rows[i], false);
    if (i == 4 || i == 5 || i == 7)
` + paymentProbeAssertion("result", "FIELD_INTEGRITY_EXCEPTION", "PaymentGatewayProviderId", "Payment Gateway Provider ID: id value of incorrect type: 001000000008751AAA") + `
    else if (i < 2)
` + paymentProbeAssertion("result", "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", "", "insufficient access rights on cross-reference id: 0XA000000008751") + `
    else
` + paymentProbeAssertion("result", "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", "", "insufficient access rights on cross-reference id: 0cJ000000008751") + "}"
	for api := 50; api <= 68; api++ {
		runPaymentProbe(t, api, true, source)
		if api != 62 && api != 67 {
			runPaymentProbe(t, api, false, source)
		}
	}
}
