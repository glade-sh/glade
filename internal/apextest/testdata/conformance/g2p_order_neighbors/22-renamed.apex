Savepoint baseline = Database.setSavepoint();
Account customer = new Account(Name='Maple Account');
Product2 product = new Product2(Name='Maple Staple', IsActive=true);
Pricebook2 book = new Pricebook2(Name='Maple Prices', IsActive=true);
insert customer;
insert product;
insert book;
insert new PricebookEntry(Pricebook2Id=[SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id,
    Product2Id=product.Id, IsActive=true, UnitPrice=10);
PricebookEntry price = new PricebookEntry(Pricebook2Id=book.Id, Product2Id=product.Id, IsActive=true, UnitPrice=10);
insert price;
List<Order> parents = new List<Order>{
    new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=book.Id, Status='MapleDraft'),
    new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=book.Id, Status='MapleDraft')
};
insert parents;
insert new OrderItem(OrderId=parents[1].Id, PricebookEntryId=price.Id, Quantity=1, UnitPrice=10);
parents[1].Status='MapleActivated';
update parents[1];
Set<Id> parentIds = new Map<Id, Order>(parents).keySet();
for (Order parent : [SELECT Id, Status, StatusCode FROM Order WHERE Id IN :parentIds ORDER BY Status]) {
    System.debug('R5G2|22|category|' + parent.Status + '|' + parent.StatusCode);
    Order reduction = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=book.Id,
        Status='Draft', IsReductionOrder=true, OriginalOrderId=parent.Id);
    Database.SaveResult outcome = Database.insert(reduction, false);
    if (outcome.isSuccess()) System.debug('R5G2|22|reduction-of-' + parent.Status + '|success');
    for (Database.Error failure : outcome.getErrors()) {
        System.debug('R5G2|22|reduction-of-' + parent.Status + '|' + failure.getStatusCode()
            + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
Database.rollback(baseline);
