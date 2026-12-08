Account account = new Account(Name = 'Order account');
insert account;
Order original = new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft');
insert original;
Database.SaveResult outcome = Database.insert(new Order(
    AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft', OriginalOrderId = original.Id
), false);
