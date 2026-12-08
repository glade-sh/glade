package vm

import (
	"fmt"
	"testing"
)

const opportunityLineItemPriceSetup = `
Id book = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
Product2 product = new Product2(Name='Catalog item', IsActive=true);
insert product;
PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id, UnitPrice=30, IsActive=true);
insert entry;
Opportunity deal = new Opportunity(Name='Deal', StageName='Prospecting', CloseDate=Date.today(), Pricebook2Id=book);
insert deal;
OpportunityLineItem line = new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=entry.Id, Quantity=2, UnitPrice=10);
insert line;
`

// Grid int6 chunk 08, methodfixture-cb0d242c013c7c40764bb409, APIs 50–68.
func TestOpportunityLineItemPriceScaleNativeConformance(t *testing.T) {
	const source = opportunityLineItemPriceSetup + `
update new OpportunityLineItem(Id=line.Id, Quantity=4);
update new OpportunityLineItem(Id=line.Id, TotalPrice=60);
OpportunityLineItem queried = [SELECT Quantity, UnitPrice, TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id];
System.assertEquals('60.00', JSON.serialize(queried.TotalPrice));
System.assertEquals('15.00', JSON.serialize(queried.UnitPrice));
queried.UnitPrice = 12;
update queried;
OpportunityLineItem saved = [SELECT UnitPrice, TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id];
System.assertEquals('12.00', JSON.serialize(saved.UnitPrice));
System.assertEquals('48.00', JSON.serialize(saved.TotalPrice));
`
	for api := 50; api <= 68; api++ {
		t.Run(fmt.Sprint(api), func(t *testing.T) {
			runFinanceOrderProbe(t, api, source)
		})
	}
}

func TestOpportunityLineItemQueriedUnitPriceUnchangedOnTotalUpdate(t *testing.T) {
	const source = opportunityLineItemPriceSetup + `
OpportunityLineItem queried = [SELECT UnitPrice, TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id];
Decimal originalUnitPrice = queried.UnitPrice;
queried.UnitPrice = originalUnitPrice;
queried.TotalPrice = 60;
update queried;
OpportunityLineItem saved = [SELECT UnitPrice, TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id];
System.assertEquals(30, saved.UnitPrice);
System.assertEquals(60, saved.TotalPrice);
`
	runFinanceOrderProbe(t, 68, source)
}
