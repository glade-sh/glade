@IsTest private class SalesLineProbe {
    @IsTest static void missingPricebookEntry() {
        probeMissingPricebookEntry(false);
    }

    @IsTest static void missingPricesAndPricebookEntry() {
        probeMissingPricebookEntry(true);
    }

    private static void probeMissingPricebookEntry(Boolean omitUnitPrice) {
        Product2 product = new Product2(Name = 'Product', IsActive = true);
        insert product;
        Id pricebook = Test.getStandardPricebookId();
        PricebookEntry entry = new PricebookEntry(Pricebook2Id = pricebook, Product2Id = product.Id, UnitPrice = 1, IsActive = true);
        insert entry;
        Opportunity opportunity = new Opportunity(Name = 'Opportunity', StageName = 'Prospecting', CloseDate = Date.today(), Pricebook2Id = pricebook);
        insert opportunity;
        OpportunityLineItem line = new OpportunityLineItem(OpportunityId = opportunity.Id, Quantity = 1);
        if (!omitUnitPrice) {
            line.UnitPrice = 1;
        }
        Database.SaveResult missing = Database.insert(line, false);
        insert new OpportunityLineItem(OpportunityId = opportunity.Id, PricebookEntryId = entry.Id, Quantity = 1, UnitPrice = 1);
        observe(missing);
    }

    @IsTest static void nonReductionOriginalOrder() {
        Account account = new Account(Name = 'Order customer');
        insert account;
        Order original = new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft');
        insert original;
        Database.SaveResult result = Database.insert(new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft', OriginalOrderId = original.Id), false);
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
