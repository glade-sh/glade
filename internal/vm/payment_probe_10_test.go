package vm

import (
	"fmt"
	"testing"
)

// R5G2-10 exercises both insert paths and the status/mode precedence.
func TestPaymentProbe10ProcessingMode(t *testing.T) {
	for api := 50; api <= 68; api++ {
		source := fmt.Sprintf(`
Boolean earlyAlternative = %t;
Boolean firstVersion = %t;
Map<String, Schema.SObjectType> types = Schema.getGlobalDescribe();
PaymentAuthorization authorization = new PaymentAuthorization(Amount=7, Status='Draft', ProcessingMode='External');
insert authorization;
for (String name : new List<String>{'AlternativePaymentMethod', 'CardPaymentMethod', 'DigitalWallet', 'Payment',
    'PaymentAuthorization', 'PaymentAuthAdjustment', 'Refund'}) {
    Schema.SObjectType token = types.get(name);
    if (firstVersion && (name == 'AlternativePaymentMethod' || name == 'PaymentAuthAdjustment')) {
        System.assertEquals(null, token, name);
        continue;
    }
    System.assertNotEquals(null, token, name);
    Boolean method = name.endsWith('Method') || name == 'DigitalWallet';
    for (String mode : new List<String>{'Salesforce', 'salesforce', 'SALESFORCE'}) {
        for (Boolean badStatus : new List<Boolean>{false, true}) {
            for (Boolean upsertRow : new List<Boolean>{false, true}) {
                SObject row = token.newSObject();
                row.put('Status', badStatus ? 'Apricot Lantern' : (method ? 'Active' : 'Draft'));
                row.put('ProcessingMode', mode);
                if (!method) row.put('Amount', 7);
                if (name == 'Payment') row.put('Type', 'Sale');
                if (name == 'Refund') row.put('Type', 'Referenced');
                if (name == 'PaymentAuthAdjustment') {
                    row.put('Type', 'Reversal');
                    row.put('PaymentAuthorizationId', authorization.Id);
                }
                Boolean succeeded;
                List<Database.Error> failures;
                if (upsertRow) {
                    Database.UpsertResult outcome = Database.upsert(row, false);
                    succeeded = outcome.isSuccess();
                    failures = outcome.getErrors();
                } else {
                    Database.SaveResult outcome = Database.insert(row, false);
                    succeeded = outcome.isSuccess();
                    failures = outcome.getErrors();
                }
                String label = name + '/' + mode + '/' + badStatus + '/' + upsertRow;
                if (!badStatus && earlyAlternative && name == 'AlternativePaymentMethod') {
                    System.assertEquals(true, succeeded, label);
                } else {
                    System.assertEquals(false, succeeded, label);
                    System.assertEquals(1, failures.size(), label);
                    Database.Error failure = failures[0];
                    System.assertEquals('INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST', String.valueOf(failure.getStatusCode()), label);
                    System.assertEquals(badStatus ? 'Status' : 'ProcessingMode', String.join(failure.getFields(), ','), label);
                    System.assertEquals(badStatus ? 'Status: bad value for restricted picklist field: Apricot Lantern' :
                        'Salesforce is an invalid value for Processing Mode.', failure.getMessage(), label);
                }
            }
        }
    }
}
`, api >= 51 && api <= 53, api == 50)
		runPaymentProbe(t, api, false, source)
	}
}
