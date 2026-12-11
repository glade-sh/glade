@IsTest
private class OrderDraftProbeTest {
    @IsTest
    static void report() {
        Account customer = new Account(Name = 'Reduction probe account');
        insert customer;
        Pricebook2 book = new Pricebook2(Name = 'Reduction probe book', IsActive = true);
        insert book;
        Order original = new Order(AccountId = customer.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft');
        insert original;
        Order reduction = new Order(AccountId = customer.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft',
            IsReductionOrder = true, OriginalOrderId = original.Id);
        Database.SaveResult saved = Database.insert(reduction, false);
        String r = 'original=' + (original.Id != null) + '|saved=' + saved.isSuccess();
        for (Database.Error problem : saved.getErrors()) {
            r += '|code=' + problem.getStatusCode() + '|message=' + problem.getMessage() + '|fields=' + String.join(problem.getFields(), ',');
        }
        try {
            insert reduction.clone(false, true);
            r += '|dml=none';
        } catch (DmlException e) {
            r += '|dmlcode=' + e.getDmlType(0) + '|dmlmessage=' + e.getDmlMessage(0) + '|dmlfields=' + String.join(e.getDmlFieldNames(0), ',') + '|text=' + e.getMessage();
        }
        System.assert(false, 'P|order|draft_original|' + r);
    }
    @IsTest
    static void uncaught() {
        Account customer = new Account(Name = 'Reduction probe account');
        insert customer;
        Pricebook2 book = new Pricebook2(Name = 'Reduction probe book', IsActive = true);
        insert book;
        Order original = new Order(AccountId = customer.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft');
        insert original;
        Order reduction = new Order(AccountId = customer.Id, EffectiveDate = Date.today(), Pricebook2Id = book.Id, Status = 'Draft',
            IsReductionOrder = true, OriginalOrderId = original.Id);
        insert reduction;
    }
}
