@IsTest
private class ProductDeleteMessageProbe {
    private static void observe(Boolean linked, Boolean orderLinked) {
        Id book = Test.getStandardPricebookId();
        update new Pricebook2(Id = book, IsActive = true);
        Product2 product = new Product2(Name = 'Synthetic 0', IsActive = true);
        insert product;
        PricebookEntry entry = new PricebookEntry(Product2Id = product.Id, Pricebook2Id = book, UnitPrice = 1, IsActive = true);
        insert entry;
        Account account = new Account(Name = 'Synthetic');
        insert account;
        if (linked) {
            Opportunity opp = new Opportunity(Name = 'Synthetic', AccountId = account.Id, Pricebook2Id = book,
                StageName = 'Prospecting', CloseDate = Date.today());
            insert opp;
            insert new OpportunityLineItem(OpportunityId = opp.Id, PricebookEntryId = entry.Id, Quantity = 1, UnitPrice = 1);
        }
        String orderItemNumber;
        if (orderLinked) {
            Order ord = new Order(AccountId = account.Id, Status = 'Draft', EffectiveDate = Date.today(), Pricebook2Id = book);
            insert ord;
            OrderItem item = new OrderItem(OrderId = ord.Id, PricebookEntryId = entry.Id, Quantity = 1, UnitPrice = 1);
            insert item;
            orderItemNumber = [SELECT OrderItemNumber FROM OrderItem WHERE Id = :item.Id].OrderItemNumber;
        }
        Database.DeleteResult result = Database.delete(product, false);
        List<Object> errors = new List<Object>();
        for (Database.Error error : result.getErrors()) {
            String message = error.getMessage();
            if (orderItemNumber != null) {
                message = message.replace(orderItemNumber, '<orderItemNumber>');
            }
            errors.add(new Map<String, Object>{'status' => String.valueOf(error.getStatusCode()), 'message' => message});
        }
        Map<String, Object> observation = new Map<String, Object>{'success' => result.isSuccess(), 'errors' => errors,
            'remaining' => [SELECT COUNT() FROM Product2 WHERE Id = :product.Id]};
        System.assert(false, 'OBS|' + JSON.serialize(observation));
    }

    @IsTest static void unusedProduct() { observe(false, false); }
    @IsTest static void opportunityProduct() { observe(true, false); }
    @IsTest static void opportunityAndOrderProduct() { observe(true, true); }
}
