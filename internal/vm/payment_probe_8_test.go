package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G2-8 records the two distinct SaveResult errors in native order.
func TestPaymentProbe8RequiredGatewayLookups(t *testing.T) {
	for api := 50; api <= 68; api++ {
		runPaymentProbe(t, api, false, `
Id provider = '0cJ000000000001';
Id credential = '0XA000000000001';
List<PaymentGateway> rows = new List<PaymentGateway>{
    new PaymentGateway(),
    new PaymentGateway(PaymentGatewayProviderId=null, MerchantCredentialId=null),
    new PaymentGateway(PaymentGatewayProviderId=provider, MerchantCredentialId=null),
    new PaymentGateway(PaymentGatewayProviderId=null, MerchantCredentialId=credential)
};
List<List<String>> expected = new List<List<String>>{
    new List<String>{'PaymentGatewayProviderId', 'MerchantCredentialId'},
    new List<String>{'PaymentGatewayProviderId', 'MerchantCredentialId'},
    new List<String>{'MerchantCredentialId'},
    new List<String>{'PaymentGatewayProviderId'}
};
for (Integer i=0; i<rows.size(); i++) {
    rows[i].PaymentGatewayName = 'Gateway';
    rows[i].Status = 'Active';
    Database.SaveResult result = Database.insert(rows[i], false);
    System.assertEquals(false, result.isSuccess(), 'Gateway input ' + i);
    System.assertEquals(expected[i].size(), result.getErrors().size(), 'Gateway input ' + i);
    for (Integer j=0; j<expected[i].size(); j++) {
        Database.Error failure = result.getErrors()[j];
        System.assertEquals('REQUIRED_FIELD_MISSING', String.valueOf(failure.getStatusCode()));
        System.assertEquals(expected[i][j], String.join(failure.getFields(), ','));
        System.assertEquals('Required fields are missing: [' + expected[i][j] + ']', failure.getMessage());
    }
}
`)
	}
}

func TestPaymentGatewayThrowingInsertCountsFailedRows(t *testing.T) {
	runPaymentProbe(t, 67, false, `
PaymentGateway missingLookups = new PaymentGateway(PaymentGatewayName='Missing lookups', Status='Active');
Boolean caught = false;
try {
    insert missingLookups;
} catch (DmlException problem) {
    caught = true;
    System.assertEquals(1, problem.getNumDml());
    System.assertEquals(0, problem.getDmlIndex(0));
    System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, problem.getDmlType(0));
}
System.assert(caught);
`)
}

func runPaymentProbe(t *testing.T, api int, named bool, source string) {
	t.Helper()
	version := fmt.Sprintf("%d.0", api)
	route := "anonymous"
	if named {
		route = "saved"
	}
	t.Run(version+"/"+route, func(t *testing.T) {
		org := storage.NewOrgState()
		org.APIVersion = version
		for _, name := range []string{"PaymentGateway", "PaymentGatewayProvider", "NamedCredential", "AlternativePaymentMethod", "CardPaymentMethod", "DigitalWallet", "Payment", "PaymentAuthorization", "PaymentAuthAdjustment", "Refund", "RefundLinePayment", "FinanceTransaction"} {
			storage.EnsureStandardObject(&org, name)
		}
		for name, id := range map[string]storage.ID{"PaymentGatewayProvider": "0cJ000000000001", "NamedCredential": "0XA000000000001"} {
			object, _ := storage.EnsureMutableObjectRecords(&org, name)
			if object == nil {
				t.Fatalf("missing fixture object %s", name)
			}
			object.PutRecord(id, storage.Record{ID: id, Object: name})
			org.Objects[name] = *object
		}
		machine := New(nil)
		machine.SetOrg(&org)
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: version})
		if err != nil {
			t.Fatal(err)
		}
		if named {
			method := Method{Name: "PaymentProbe.run", ClassName: "PaymentProbe", IsStatic: true, APIVersion: version, SourceContextBound: true, Program: program}
			if err := machine.RegisterClass(Class{Name: "PaymentProbe", APIVersion: version, Methods: map[string]Method{"run": method}}); err != nil {
				t.Fatal(err)
			}
			_, err = machine.callMethod(method, nil, &Result{})
		} else {
			_, err = machine.Execute(program)
		}
		if err != nil {
			t.Fatal(err)
		}
	})
}

func paymentProbeAssertion(result, status, fields, message string) string {
	return fmt.Sprintf(`{
     System.assertEquals(false, %[1]s.isSuccess());
     System.assertEquals(1, %[1]s.getErrors().size());
     Database.Error failure = %[1]s.getErrors()[0];
     System.assertEquals('%[2]s', String.valueOf(failure.getStatusCode()));
     System.assertEquals('%[3]s', String.join(failure.getFields(), ','));
     System.assertEquals('%[4]s', failure.getMessage());
 }
 `, result, status, fields, strings.ReplaceAll(message, "'", "\\'"))
}
