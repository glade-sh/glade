package vm

import (
	"fmt"
	"testing"
)

// R5G2-16 captures both insert routes, including row indices on failure.
func TestOpportunityLineItemPricebookProbe(t *testing.T) {
	const source = `
Id bookId = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
Product2 product = new Product2(Name='Probe product', IsActive=true);
insert product;
PricebookEntry entry = new PricebookEntry(Pricebook2Id=bookId, Product2Id=product.Id, UnitPrice=7, IsActive=true);
insert entry;
Opportunity deal = new Opportunity(Name='Probe deal', StageName='Prospecting', CloseDate=Date.today(), Pricebook2Id=bookId);
insert deal;
String suffix = ', unknown (versions 3.0 and higher must specify pricebook entry id, others must specify product id)';
for (Boolean useUpsert : new List<Boolean>{false, true}) {
    for (Boolean allOrNone : new List<Boolean>{true, false}) {
        List<OpportunityLineItem> rows = new List<OpportunityLineItem>{
            new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=entry.Id, Quantity=1, TotalPrice=7),
            new OpportunityLineItem(OpportunityId=deal.Id, Quantity=1, TotalPrice=7),
            new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=null, Quantity=1, TotalPrice=7)
        };
        try {
            List<List<Database.Error>> results = new List<List<Database.Error>>();
            if (useUpsert) {
                for (Database.UpsertResult row : Database.upsert(rows, allOrNone)) results.add(row.getErrors());
            } else {
                for (Database.SaveResult row : Database.insert(rows, allOrNone)) results.add(row.getErrors());
            }
            System.assertEquals(false, allOrNone);
            System.assertEquals(3, results.size());
            System.assertEquals(0, results[0].size());
            for (Integer i = 1; i <= 2; i++) {
                System.assertEquals(1, results[i].size());
                String field = i == 1 ? 'PricebookEntryId' : 'unknown';
                Database.Error failure = results[i][0];
                System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, failure.getStatusCode());
                System.assertEquals(new List<String>{field, 'unknown'}, failure.getFields());
                System.assertEquals('field integrity exception: ' + field + suffix, failure.getMessage());
            }
        } catch (DmlException failure) {
            System.assertEquals(true, allOrNone);
            System.assertEquals(2, failure.getNumDml());
            for (Integer i = 0; i <= 1; i++) {
                String field = i == 0 ? 'PricebookEntryId' : 'unknown';
                System.assertEquals(i + 1, failure.getDmlIndex(i));
                System.assertEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(failure.getDmlStatusCode(i)));
                System.assertEquals(new List<String>{field, 'unknown'}, failure.getDmlFieldNames(i));
                System.assertEquals('field integrity exception: ' + field + suffix, failure.getDmlMessage(i));
            }
        }
    }
}
`
	for api := 50; api <= 68; api++ {
		t.Run(fmt.Sprint(api), func(t *testing.T) {
			runFinanceOrderProbe(t, api, source)
		})
	}
}
