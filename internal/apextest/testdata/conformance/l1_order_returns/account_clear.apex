Account account = new Account(Name = 'Order account');
insert account;
Database.SaveResult saved = Database.insert(
    new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft'), false, AccessLevel.SYSTEM_MODE
);
System.assert(saved.isSuccess());
Id savedId = saved.getId();
SObject patch = Schema.SObjectType.Order.newSObject(savedId);
patch.put('AccountId', null);
Database.SaveResult outcome = Database.update(patch, false, AccessLevel.SYSTEM_MODE);
if (!outcome.isSuccess()) System.assertEquals(account.Id, [SELECT AccountId FROM Order WHERE Id = :savedId].AccountId);
