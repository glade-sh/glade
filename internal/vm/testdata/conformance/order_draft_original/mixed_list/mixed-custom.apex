Account customer = new Account(Name='Probe account');
insert customer;
Id bookId = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
Product2 product = new Product2(Name='Probe product', IsActive=true);
insert product;
PricebookEntry price = new PricebookEntry(Pricebook2Id=bookId, Product2Id=product.Id, IsActive=true, UnitPrice=10);
insert price;

List<Order> parents = new List<Order>{
    new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=bookId, Status='MapleDraft'),
    new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=bookId, Status='MapleDraft')
};
insert parents;
insert new OrderItem(OrderId=parents[1].Id, PricebookEntryId=price.Id, Quantity=1, UnitPrice=10);
parents[1].Status='MapleActivated';
update parents[1];
Id draftId = parents[0].Id;
Id activatedId = parents[1].Id;
System.assertEquals('Draft', [SELECT StatusCode FROM Order WHERE Id=:draftId].StatusCode);
System.assertEquals('Activated', [SELECT StatusCode FROM Order WHERE Id=:activatedId].StatusCode);
List<Order> reductions = new List<Order>();
for (Order parent : parents) reductions.add(new Order(AccountId=customer.Id,
    EffectiveDate=Date.today(), Pricebook2Id=bookId, Status='Draft', IsReductionOrder=true, OriginalOrderId=parent.Id));
List<Database.SaveResult> outcome = Database.insert(reductions, false);
System.assertEquals(true, outcome[1].isSuccess());
Database.SaveResult single = outcome[0];
if (!single.isSuccess()) {
    Database.Error err = single.getErrors()[0];
    System.assert(false, 'OBS=' + JSON.serialize(new List<String>{String.valueOf(err.getStatusCode()), err.getMessage(), String.join(err.getFields(), ','), String.valueOf(single.getErrors().size())}));
}
System.assertNotEquals(null, single.getId());
