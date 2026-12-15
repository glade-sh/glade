Account customer = new Account(Name = 'Reduction probe account');
insert customer;
Pricebook2 book = new Pricebook2(Name = 'Reduction probe book', IsActive = true);
insert book;
Order original = new Order(AccountId = customer.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft');
insert original;
Order reduction = new Order(AccountId = customer.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft',
    IsReductionOrder = true, OriginalOrderId = original.Id);
insert reduction;
