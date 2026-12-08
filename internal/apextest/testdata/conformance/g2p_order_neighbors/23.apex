Savepoint baseline = Database.setSavepoint();
Account customer = new Account(Name='Cedar Account');
Product2 product = new Product2(Name='Cedar Bolt', IsActive=true);
Pricebook2 book = new Pricebook2(Name='Cedar Prices', IsActive=true);
insert customer;
insert product;
insert book;
insert new PricebookEntry(Pricebook2Id=[SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id,
    Product2Id=product.Id, IsActive=true, UnitPrice=10);
PricebookEntry price = new PricebookEntry(Pricebook2Id=book.Id, Product2Id=product.Id, IsActive=true, UnitPrice=10);
insert price;
Order original = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Status='Draft', Pricebook2Id=book.Id);
insert original;
OrderItem originalLine = new OrderItem(OrderId=original.Id, PricebookEntryId=price.Id, Quantity=2, UnitPrice=10);
insert originalLine;
original.Status='Activated';
update original;
Order reduction = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Status='Draft', Pricebook2Id=book.Id,
    IsReductionOrder=true, OriginalOrderId=original.Id);
Database.SaveResult reductionSetup = Database.insert(reduction, false);
List<Database.SaveResult> results = new List<Database.SaveResult>();
List<String> labels = new List<String>();
if (reductionSetup.isSuccess()) {
    results.add(Database.insert(new OrderItem(OrderId=reduction.Id, OriginalOrderItemId=originalLine.Id,
        PricebookEntryId=price.Id, Quantity=0, UnitPrice=10), false));
    labels.add('linked-reduction-zero');
} else {
    for (Database.Error failure : reductionSetup.getErrors()) {
        System.debug('R5G2|23|setup-reduction|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
ReturnOrder returned = new ReturnOrder(AccountId=customer.Id);
Database.SaveResult returnSetup = Database.insert(returned, false);
if (returnSetup.isSuccess()) {
    results.add(Database.insert(new ReturnOrderLineItem(ReturnOrderId=returned.Id,
        Product2Id=product.Id, QuantityReturned=-1), false));
    labels.add('negative-return');
} else {
    for (Database.Error failure : returnSetup.getErrors()) {
        System.debug('R5G2|23|setup-return|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
for (Integer i=0; i<results.size(); i++) {
    if (results[i].isSuccess()) System.debug('R5G2|23|' + labels[i] + '|success');
    for (Database.Error failure : results[i].getErrors()) {
        System.debug('R5G2|23|' + labels[i] + '|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
Database.rollback(baseline);
