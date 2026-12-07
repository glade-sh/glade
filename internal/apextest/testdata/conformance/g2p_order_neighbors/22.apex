Savepoint baseline = Database.setSavepoint();
Account customer = new Account(Name='Maple Account');
insert customer;
Pricebook2 book = new Pricebook2(Name='Maple Prices', IsActive=true);
insert book;
Order parent = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Pricebook2Id=book.Id, Status='Draft');
insert parent;
Database.SaveResult outcome = Database.insert(new Order(AccountId=customer.Id, EffectiveDate=Date.today(),
    Pricebook2Id=book.Id, Status='Draft', IsReductionOrder=true, OriginalOrderId=parent.Id), false);
if (outcome.isSuccess()) System.debug('R5G2|22|reduction-of-draft|success');
for (Database.Error failure : outcome.getErrors()) {
    System.debug('R5G2|22|reduction-of-draft|' + failure.getStatusCode()
        + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
}
Database.rollback(baseline);
