package vm

import (
	"testing"
)

// R5G2-11 distinguishes a rejected Refund from a rejected RefundLinePayment.
func TestPaymentProbe11RefundStatus(t *testing.T) {
	source := `
PaymentAuthorization authorization = new PaymentAuthorization(Amount=7, Status='Draft', ProcessingMode='External');
insert authorization;
Payment capture = new Payment(Amount=7, Status='Processed', Type='Capture', ProcessingMode='External');
insert capture;
Database.SaveResult sale = Database.insert(new Payment(Amount=7, Status='Draft', Type='Sale',
    ProcessingMode='External', PaymentAuthorizationId=authorization.Id), false);
` + paymentProbeAssertion("sale", "INVALID_FIELD_FOR_INSERT_UPDATE", "PaymentAuthorizationId", "Payment Authorization can exist only when Type is Capture") + `
for (String status : new List<String>{'Canceled','Failed'}) {
    Refund refund = new Refund(Amount=7, Status=status, Type='Referenced', ProcessingMode='External');
    insert refund;
    Database.SaveResult line = Database.insert(new RefundLinePayment(PaymentId=capture.Id, RefundId=refund.Id,
        Amount=1, Type='Applied', HasBeenUnapplied='No'), false);
` + paymentProbeAssertion("line", "FIELD_INTEGRITY_EXCEPTION", "", "The refund's status must be processed") + `
}
Database.SaveResult pending = Database.insert(new Refund(Amount=7, Status='Pending', Type='Referenced', ProcessingMode='External'), false);
` + paymentProbeAssertion("pending", "INVALID_STATUS", "Status", "Processing mode External does not support status value Pending.")
	for api := 50; api <= 68; api++ {
		if api != 62 && api != 67 {
			runPaymentProbe(t, api, false, source)
		}
	}
}
