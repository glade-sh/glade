Account account = new Account(Name = 'Reduction account');
insert as system account;
Pricebook2 book = new Pricebook2(Name = 'Reduction price book', IsActive = true);
insert as system book;
Order original = new Order(AccountId = account.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft');
insert as system original;
Order reduction = new Order(AccountId = account.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id,
    Status = 'Draft', IsReductionOrder = true, OriginalOrderId = original.Id);
Database.SaveResult outcome = Database.insert(new List<Order>{reduction}, false, AccessLevel.SYSTEM_MODE)[0];

try {
    insert as system new List<Order>{
        new Order(AccountId = account.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft'),
        reduction
    };
    System.assert(false, 'Expected system-mode list rejection');
} catch (DmlException failure) {
    System.assertEquals(1, failure.getDmlIndex(0));
    System.assertEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(failure.getDmlStatusCode(0)));
    System.assertEquals('OriginalOrderId', String.join(failure.getDmlFieldNames(0), ','));
}
