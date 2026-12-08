@IsTest
private class StandardInsertProbe {
    private static SObject make(String typeName, Map<String,Object> fields) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(typeName);
        if (token == null) return null;
        SObject row = token.newSObject();
        for (String field : fields.keySet()) row.put(field, fields.get(field));
        return row;
    }

    private static String errors(Database.Error[] faults) {
        List<String> out = new List<String>();
        for (Database.Error fault : faults) {
            List<String> fields = fault.getFields();
            if (fields == null) fields = new List<String>();
            out.add(String.valueOf(fault.getStatusCode()) + '[' + String.join(fields, ',') + ']');
        }
        return String.join(out, '+');
    }

    private static String observe(String typeName, Map<String,Object> values, List<String> inspect) {
        try {
            SObject row = make(typeName, values);
            if (row == null) return 'OBJECT_UNAVAILABLE';
            Database.SaveResult result = Database.insert(row, false);
            if (!result.isSuccess()) return errors(result.getErrors());
            if (inspect.isEmpty()) return 'SUCCESS';
            Id rowId = result.getId();
            List<SObject> stored = Database.query('SELECT ' + String.join(inspect, ',')
                + ' FROM ' + typeName + ' WHERE Id = :rowId');
            List<String> observed = new List<String>();
            for (String field : inspect) {
                Object value = stored[0].get(field);
                if (field == 'Product2Id' && value != null) {
                    Id entryId = (Id) values.get('PricebookEntryId');
                    value = value == [SELECT Product2Id FROM PricebookEntry WHERE Id = :entryId].Product2Id
                        ? 'derived-product' : 'different-product';
                }
                observed.add(field + '=' + String.valueOf(value));
            }
            return 'SUCCESS:' + String.join(observed, ',');
        } catch (Exception e) {
            return 'EXCEPTION:' + e.getTypeName() + ':' + e.getMessage();
        }
    }

    @IsTest static void probe() {
        Id book = Test.getStandardPricebookId();
        Product2 product = new Product2(Name='G4 Lark', IsActive=true);
        insert product;
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id, UnitPrice=17, IsActive=true);
        insert entry;
        Account acct = new Account(Name='G4 Alder');
        insert acct;
        Opportunity opp = new Opportunity(Name='G4 Hazel', AccountId=acct.Id, StageName='Prospecting',
            CloseDate=Date.newInstance(2034,3,5), Pricebook2Id=book);
        insert opp;
        SObject quote = make('Quote', new Map<String,Object>{'Name'=>'G4 Rowan','OpportunityId'=>opp.Id,'Pricebook2Id'=>book});
        insert quote;
        PricebookEntry deletedEntry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id,
            UnitPrice=18, IsActive=true, UseStandardPrice=false);
        Product2 alternate = new Product2(Name='G4 Spruce', IsActive=true);
        insert alternate;
        deletedEntry.Product2Id=alternate.Id;
        insert deletedEntry;
        delete deletedEntry;
        Map<String,String> observations = new Map<String,String>();
        observations.put('pricebook_entry_omitted', observe('QuoteLineItem', new Map<String,Object>{'QuoteId'=>quote.Id, 'Quantity'=>1, 'UnitPrice'=>17}, new List<String>{}));
        observations.put('pricebook_entry_deleted', observe('QuoteLineItem', new Map<String,Object>{'QuoteId'=>quote.Id, 'PricebookEntryId'=>deletedEntry.Id, 'Quantity'=>1, 'UnitPrice'=>17}, new List<String>{}));
        System.assert(false, 'CAPTURE|' + JSON.serialize(observations));
    }
}
