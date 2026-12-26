package vm

import (
	"fmt"
	"testing"
)

const orderProbeSetup = `
Account customer = new Account(Name='Probe account');
insert customer;
Id bookId = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
Product2 product = new Product2(Name='Probe product', IsActive=true);
insert product;
PricebookEntry price = new PricebookEntry(Pricebook2Id=bookId, Product2Id=product.Id, IsActive=true, UnitPrice=10);
insert price;
`

// R5G2-21 captures the order of errors and the Seller visibility boundary.
func TestOrderClearProbe(t *testing.T) {
	const source = orderProbeSetup + `
Order current = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Status='Draft', Pricebook2Id=bookId);
insert current;
insert new OrderItem(OrderId=current.Id, PricebookEntryId=price.Id, Quantity=1, UnitPrice=10);
current.Status='Activated';
update current;
Order patch = new Order(Id=current.Id, AccountId=null);
List<List<Database.Error>> orderFailures = new List<List<Database.Error>>{
    Database.update(patch, false).getErrors(), Database.upsert(patch, false).getErrors()
};
for (List<Database.Error> failures : orderFailures) {
    System.assertEquals(2, failures.size());
    System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, failures[0].getStatusCode());
    System.assertEquals(0, failures[0].getFields().size());
    System.assertEquals('Select an account.', failures[0].getMessage());
    System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, failures[1].getStatusCode());
    System.assertEquals(new List<String>{'AccountId'}, failures[1].getFields());
    System.assertEquals('You can\'t edit Account Name on activated orders.: Account ID', failures[1].getMessage());
}
System.assertEquals(customer.Id, [SELECT AccountId FROM Order WHERE Id=:current.Id].AccountId);
Database.Error seedFailure = Database.insert(new Order(AccountId=null, EffectiveDate=Date.today(), Status='Draft'), false).getErrors()[0];
System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, seedFailure.getStatusCode());
System.assertEquals(0, seedFailure.getFields().size());
System.assertEquals('Select an account.', seedFailure.getMessage());

Schema.SObjectType sellerType = Schema.getGlobalDescribe().get('Seller');
System.assertEquals(%t, sellerType != null);
if (sellerType != null) {
    Individual party = new Individual(LastName='Probe party');
    insert party;
    SObject seller = sellerType.newSObject();
    seller.put('Name', 'Probe seller');
    seller.put('PartyId', party.Id);
    insert seller;
    SObject sellerPatch = sellerType.newSObject(seller.Id);
    sellerPatch.put('PartyId', null);
    List<List<Database.Error>> sellerFailures = new List<List<Database.Error>>{
        Database.update(sellerPatch, false).getErrors(), Database.upsert(sellerPatch, false).getErrors()
    };
    for (List<Database.Error> failures : sellerFailures) {
        System.assertEquals(1, failures.size());
        System.assertEquals(StatusCode.INVALID_INPUT, failures[0].getStatusCode());
        System.assertEquals(0, failures[0].getFields().size());
        System.assertEquals('The seller must have either an account or party field, but not both.', failures[0].getMessage());
    }
}
`
	for api := 50; api <= 68; api++ {
		t.Run(fmt.Sprint(api), func(t *testing.T) {
			runFinanceOrderProbe(t, api, fmt.Sprintf(source, api >= 53))
		})
	}
}

func TestOrderClearProbeSellerDescribeCache(t *testing.T) {
	machine := newFinanceOrderProbeVM("68.0")
	for _, api := range []string{"53.0", "52.0", "53.0"} {
		machine.currentMethod.APIVersion = api
		_, present := machine.globalDescribeMapValue().Coll.GetMap()[mapKey(String("seller"))]
		if present != (api == "53.0") {
			t.Errorf("Seller was present at %s: %v", api, present)
		}
	}
}
