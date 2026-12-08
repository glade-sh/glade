Id original = '801000000000101';
Id account = '001000000000101';
Id book = '01s000000000001';
Database.SaveResult outcome = Database.insert(new Order(
    AccountId = account, EffectiveDate = Date.today(), Status = 'Draft', Pricebook2Id = book,
    OriginalOrderId = original, IsReductionOrder = true
), false, AccessLevel.SYSTEM_MODE);
System.assert(Database.insert(new Order(
    AccountId = account, EffectiveDate = Date.today(), Status = 'Draft', Pricebook2Id = book
), false, AccessLevel.SYSTEM_MODE).isSuccess());
