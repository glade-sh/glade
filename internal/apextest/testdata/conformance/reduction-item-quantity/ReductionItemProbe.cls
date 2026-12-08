@IsTest private class ReductionItemProbe {
    @IsTest static void positiveReductionQuantity() {
        Account account = new Account(Name = 'Order account');
        insert account;
        Id pricebook = Test.getStandardPricebookId();
        Product2 product = new Product2(Name = 'Product', IsActive = true);
        insert product;
        PricebookEntry entry = new PricebookEntry(Pricebook2Id = pricebook, Product2Id = product.Id, UnitPrice = 1, IsActive = true);
        insert entry;
        Order original = new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft', Pricebook2Id = pricebook);
        insert original;
        OrderItem item = new OrderItem(OrderId = original.Id, PricebookEntryId = entry.Id, Quantity = 2, UnitPrice = 1);
        insert item;
        original.Status = 'Activated';
        update original;
        Order reduction = new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft', Pricebook2Id = pricebook, IsReductionOrder = true, OriginalOrderId = original.Id);
        insert reduction;
        Database.SaveResult result = Database.insert(new OrderItem(OrderId = reduction.Id, OriginalOrderItemId = item.Id, PricebookEntryId = entry.Id, Quantity = 1, UnitPrice = 1), false);
        insert new OrderItem(OrderId = reduction.Id, OriginalOrderItemId = item.Id, PricebookEntryId = entry.Id, Quantity = -1, UnitPrice = 1);
        observe(result);
    }

    private static void observe(Database.SaveResult result) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            observation.put('fields', err.getFields());
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
