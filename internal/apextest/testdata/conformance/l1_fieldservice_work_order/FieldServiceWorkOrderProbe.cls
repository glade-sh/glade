@IsTest
private class FieldServiceWorkOrderProbe {
    @IsTest static void entryMustBelongToOrderPricebook() {
        Product2 product = new Product2(Name='Price book product', IsActive=true);
        insert product;
        Id standardBook = Test.getStandardPricebookId();
        insert new PricebookEntry(Pricebook2Id=standardBook, Product2Id=product.Id,
            UnitPrice=1, IsActive=true);
        Pricebook2 otherBook = new Pricebook2(Name='Other book', IsActive=true);
        insert otherBook;
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=otherBook.Id,
            Product2Id=product.Id, UnitPrice=1, IsActive=true);
        insert entry;
        WorkOrder orderRecord = new WorkOrder(Subject='Work order', Pricebook2Id=standardBook);
        insert orderRecord;
        Database.SaveResult result = Database.insert(new WorkOrderLineItem(WorkOrderId=orderRecord.Id,
            PricebookEntryId=entry.Id, Quantity=1, UnitPrice=1), false);
        if (result.isSuccess()) return;
        System.assertEquals(0, [SELECT COUNT() FROM WorkOrderLineItem WHERE WorkOrderId=:orderRecord.Id]);
        System.assertEquals(2, result.getErrors().size());
        Database.Error first = result.getErrors()[0];
        Database.Error second = result.getErrors()[1];
        System.assertEquals(first.getStatusCode(), second.getStatusCode());
        System.assertEquals(first.getMessage(), second.getMessage());
        System.assertEquals(first.getFields(), second.getFields());
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(first.getStatusCode()), first.getMessage(), String.join(first.getFields(), ',')
        }));
    }

    @IsTest static void productDirect() {
        WorkOrder orderRecord = new WorkOrder(Subject='Work order');
        insert orderRecord;
        Database.SaveResult result = Database.insert(
            new WorkOrderLineItem(WorkOrderId=orderRecord.Id, Product2Id=null), false);
        observe(result);
    }

    @IsTest static void productFromEntry() {
        Product2 product = new Product2(Name='Price book product', IsActive=true);
        insert product;
        Id pricebook = Test.getStandardPricebookId();
        PricebookEntry entry = new PricebookEntry(
            Pricebook2Id=pricebook, Product2Id=product.Id, UnitPrice=1, IsActive=true);
        insert entry;
        WorkOrder orderRecord = new WorkOrder(Subject='Work order', Pricebook2Id=pricebook);
        insert orderRecord;

        WorkOrderLineItem line = new WorkOrderLineItem(
            WorkOrderId=orderRecord.Id, PricebookEntryId=entry.Id, Quantity=1, UnitPrice=1);
        insert line;
        WorkOrderLineItem saved = [SELECT Product2Id FROM WorkOrderLineItem WHERE Id=:line.Id];
        System.assertEquals(product.Id, saved.Product2Id);
    }

    @IsTest static void queriedProductAfterEntryUpdate() {
        Product2 first = new Product2(Name='First product', IsActive=true);
        Product2 second = new Product2(Name='Second product', IsActive=true);
        insert new List<Product2>{first, second};
        Id book = Test.getStandardPricebookId();
        PricebookEntry firstEntry = new PricebookEntry(Pricebook2Id=book, Product2Id=first.Id,
            UnitPrice=1, IsActive=true);
        PricebookEntry secondEntry = new PricebookEntry(Pricebook2Id=book, Product2Id=second.Id,
            UnitPrice=1, IsActive=true);
        insert new List<PricebookEntry>{firstEntry, secondEntry};
        WorkOrder orderRecord = new WorkOrder(Subject='Work order', Pricebook2Id=book);
        insert orderRecord;
        WorkOrderLineItem original = new WorkOrderLineItem(WorkOrderId=orderRecord.Id,
            PricebookEntryId=firstEntry.Id, Quantity=1, UnitPrice=1);
        insert original;

        WorkOrderLineItem line = [SELECT Id, Product2Id, PricebookEntryId
            FROM WorkOrderLineItem WHERE Id=:original.Id];
        System.assertEquals(first.Id, line.Product2Id);
        line.PricebookEntryId = secondEntry.Id;
        Database.SaveResult firstUpdate = Database.update(line, false);
        System.assert(firstUpdate.isSuccess(), 'FS-PROBE|first|' +
            (firstUpdate.isSuccess() ? 'SUCCESS' : String.valueOf(firstUpdate.getErrors()[0].getStatusCode())));
        line.Subject = 'Updated';
        Database.SaveResult secondUpdate = Database.update(line, false);
        WorkOrderLineItem saved = [SELECT Product2Id, PricebookEntryId, Subject
            FROM WorkOrderLineItem WHERE Id=:original.Id];
        System.assertEquals(second.Id, saved.Product2Id, 'FS-PROBE|derived product');
        System.assertEquals(secondEntry.Id, saved.PricebookEntryId);
        System.assertEquals(secondUpdate.isSuccess() ? 'Updated' : original.Subject, saved.Subject);
        observe(secondUpdate);
    }

    @IsTest static void firstLineWithNullEntryAndNoOrderPricebook() {
        Product2 product = new Product2(Name='Price book product', IsActive=true);
        insert product;
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=Test.getStandardPricebookId(),
            Product2Id=product.Id, UnitPrice=1, IsActive=true);
        insert entry;
        WorkOrder orderRecord = new WorkOrder(Subject='Work order');
        insert orderRecord;
        try {
            insert new List<WorkOrderLineItem>{
                new WorkOrderLineItem(WorkOrderId=orderRecord.Id, PricebookEntryId=null),
                new WorkOrderLineItem(WorkOrderId=orderRecord.Id, PricebookEntryId=entry.Id, Quantity=1, UnitPrice=1)
            };
        } catch (DmlException error) {
            System.assertEquals(0, error.getDmlIndex(0));
            System.assertEquals(0, [SELECT COUNT() FROM WorkOrderLineItem WHERE WorkOrderId=:orderRecord.Id]);
            System.assert(false, 'DML|' + JSON.serialize(new List<String>{
                String.valueOf(error.getDmlStatusCode(0)), error.getDmlMessage(0),
                String.join(error.getDmlFieldNames(0), ',')
            }));
        }
    }

    @IsTest static void standaloneNullEntryWithNoOrderPricebookSucceeds() {
        WorkOrder orderRecord = new WorkOrder(Subject='Work order');
        insert orderRecord;
        insert new WorkOrderLineItem(WorkOrderId=orderRecord.Id, PricebookEntryId=null);
    }

    @IsTest static void compatibleEntrySurvivesPartialInsert() {
        Product2 product = new Product2(Name='Price book product', IsActive=true);
        insert product;
        Id book = Test.getStandardPricebookId();
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id,
            UnitPrice=1, IsActive=true);
        insert entry;
        WorkOrder noBook = new WorkOrder(Subject='Without book');
        WorkOrder withBook = new WorkOrder(Subject='With book', Pricebook2Id=book);
        insert new List<WorkOrder>{noBook, withBook};
        List<Database.SaveResult> results = Database.insert(new List<WorkOrderLineItem>{
            new WorkOrderLineItem(WorkOrderId=withBook.Id, PricebookEntryId=entry.Id),
            new WorkOrderLineItem(WorkOrderId=noBook.Id, PricebookEntryId=entry.Id)
        }, false);
        System.assert(results[0].isSuccess());
        System.assert(!results[1].isSuccess());
        System.assertEquals(2, results[1].getErrors().size());
        for (Database.Error error : results[1].getErrors()) {
            System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, error.getStatusCode());
            System.assertEquals(new List<String>{'PricebookEntryId'}, error.getFields());
        }
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
