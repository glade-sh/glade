@IsTest private class Int6BuiltInOrder_{apiMajor} {
    @IsTest static void observe() {
        Account parent = new Account(Name='INT6 status parent');
        insert parent;
        Id standardBookId = Test.getStandardPricebookId();
        Product2 product = new Product2(Name='INT6 activation product',IsActive=true);
        insert product;
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=standardBookId,Product2Id=product.Id,UnitPrice=1,IsActive=true);
        insert entry;
        Order row = new Order(AccountId=parent.Id,EffectiveDate=Date.today(),Status='Draft',Pricebook2Id=standardBookId);
        Database.SaveResult created = Database.insert(row,false);
        observeResult('draft-insert',created);
        if (created.isSuccess()) {
            observeState('draft-insert-value',row.Id);
            insert new OrderItem(OrderId=row.Id,PricebookEntryId=entry.Id,Quantity=1,UnitPrice=1);
            observeResult('activated-update',Database.update(new Order(Id=row.Id,Status='Activated'),false));
            observeState('activated-update-value',row.Id);
        }
        Order direct = new Order(AccountId=parent.Id,EffectiveDate=Date.today(),Status='Activated',Pricebook2Id=standardBookId);
        Database.SaveResult directResult = Database.insert(direct,false);
        observeResult('activated-insert',directResult);
        if (directResult.isSuccess()) {
            observeState('activated-insert-value',direct.Id);
        }
    }
    static void observeResult(String stage, Database.SaveResult result) {
        System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g5-03|' + stage + '|' + result.isSuccess());
        for (Database.Error err : result.getErrors()) {
            System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g5-03|' + stage + '-error|' + JSON.serialize(new List<Object>{err.getStatusCode(),err.getMessage(),err.getFields()}));
        }
    }
    static void observeState(String stage, Id orderId) {
        Order saved = [SELECT Status,StatusCode FROM Order WHERE Id=:orderId];
        System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g5-03|' + stage + '|' + JSON.serialize(new List<String>{saved.Status,saved.StatusCode}));
    }
}