package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecPartialProductDeleteRollsBackBeforeTriggerWrites(t *testing.T) {
	trigger, err := CompileAnonymous(`
List<Account> markers = new List<Account>();
for (Product2 product : Trigger.old) {
	markers.add(new Account(Name = 'Delete marker: ' + product.Name));
}
insert markers;
`)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	for _, name := range []string{"Account", "Product2", "Pricebook2", "PricebookEntry", "Opportunity", "OpportunityLineItem"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if err := machine.RegisterTrigger(Trigger{
		Name: "ProductBeforeDelete", Object: "Product2", Timing: triggerTimingBefore,
		Operation: "delete", Program: trigger,
	}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
Id pricebook = Test.getStandardPricebookId();
update new Pricebook2(Id = pricebook, IsActive = true);
Product2 blocked = new Product2(Name = 'Blocked', IsActive = true);
Product2 free = new Product2(Name = 'Free', IsActive = true);
insert new List<Product2>{blocked, free};
PricebookEntry entry = new PricebookEntry(Product2Id = blocked.Id, Pricebook2Id = pricebook, UnitPrice = 1, IsActive = true);
insert entry;
Opportunity deal = new Opportunity(Name = 'Deal', StageName = 'Prospecting', CloseDate = Date.today(), Pricebook2Id = pricebook);
insert deal;
insert new OpportunityLineItem(OpportunityId = deal.Id, PricebookEntryId = entry.Id, Quantity = 1, UnitPrice = 1);

Database.DeleteResult rejected = Database.delete(blocked, false);
System.assertEquals(false, rejected.isSuccess());
System.assertEquals(StatusCode.DELETE_FAILED, rejected.getErrors()[0].getStatusCode());
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name LIKE 'Delete marker:%'], 'failed scalar delete');

List<Database.DeleteResult> mixed = Database.delete(new List<Product2>{blocked, free}, false);
System.assertEquals(false, mixed[0].isSuccess());
System.assertEquals(StatusCode.DELETE_FAILED, mixed[0].getErrors()[0].getStatusCode());
System.assertEquals(true, mixed[1].isSuccess());
System.assertEquals(1, [SELECT COUNT() FROM Product2 WHERE Id = :blocked.Id]);
System.assertEquals(0, [SELECT COUNT() FROM Product2 WHERE Id = :free.Id]);
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Delete marker: Blocked']);
System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Delete marker: Free']);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
