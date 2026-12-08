Database.SaveResult outcome = Database.insert(new Order(AccountId=customer.Id, EffectiveDate=Date.today(),
    Pricebook2Id=bookId, Status='Draft', IsReductionOrder=true, OriginalOrderId=original.Id), false);
