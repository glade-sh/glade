package vm

import (
	"testing"
)

// R5G2-12 compares reference type validation with the next required fields.
func TestPaymentProbe12FinanceReferenceType(t *testing.T) {
	source := `
Database.SaveResult emptyType = Database.insert(new FinanceTransaction(ReferenceEntityType=null), false);
` + paymentProbeAssertion("emptyType", "REQUIRED_FIELD_MISSING", "", "These required fields must be completed: Reference Entity Type") + `
for (String value : new List<String>{'Order', 'order', 'ORDER'}) {
    Database.SaveResult inactive = Database.insert(new FinanceTransaction(ReferenceEntityType=value), false);
` + paymentProbeAssertion("inactive", "FIELD_INTEGRITY_EXCEPTION", "ReferenceEntityType", "Inactive picklist value: Order: Reference Entity Type") + `
}
Database.SaveResult unknown = Database.insert(new FinanceTransaction(ReferenceEntityType='Apricot Lantern'), false);
` + paymentProbeAssertion("unknown", "FIELD_INTEGRITY_EXCEPTION", "ReferenceEntityType", "Inactive picklist value: Apricot Lantern: Reference Entity Type") + `
Database.SaveResult other = Database.insert(new FinanceTransaction(ReferenceEntityType='Other'), false);
` + paymentProbeAssertion("other", "REQUIRED_FIELD_MISSING", "TotalAmountWithTax,TransactionDate,EffectiveDate", "Required fields are missing: [TotalAmountWithTax, TransactionDate, EffectiveDate]")
	for api := 50; api <= 68; api++ {
		if api != 62 && api != 67 {
			runPaymentProbe(t, api, false, source)
		}
	}
}
