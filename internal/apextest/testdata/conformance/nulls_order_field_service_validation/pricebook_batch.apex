Product2 product = new Product2(Name='Wrench', IsActive=true);
insert product;
Id standardBook = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
PricebookEntry standardEntry = new PricebookEntry(Pricebook2Id=standardBook, Product2Id=product.Id, UnitPrice=1, IsActive=true);
insert standardEntry;
Pricebook2 customBook = new Pricebook2(Name='Service catalog', IsActive=true);
insert customBook;
PricebookEntry foreignEntry = new PricebookEntry(Pricebook2Id=customBook.Id, Product2Id=product.Id, UnitPrice=1, IsActive=true);
insert foreignEntry;
WorkOrder firstOrder = new WorkOrder(Subject='Visit', Pricebook2Id=standardBook);
WorkOrder secondOrder = new WorkOrder(Subject='Follow-up', Pricebook2Id=customBook.Id);
insert new List<WorkOrder>{firstOrder, secondOrder};

List<WorkOrderLineItem> lines = new List<WorkOrderLineItem>{
    new WorkOrderLineItem(WorkOrderId=secondOrder.Id),
    new WorkOrderLineItem(WorkOrderId=firstOrder.Id, PricebookEntryId=foreignEntry.Id)
};
try {
    insert lines;
    System.assert(false, 'Expected incompatible pricebook');
} catch (DmlException error) {
    System.assertEquals(1, error.getNumDml());
    System.assertEquals(0, error.getDmlIndex(0));
    System.assertEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(error.getDmlStatusCode(0)));
    System.assertEquals(new List<String>{'PricebookEntryId'}, error.getDmlFieldNames(0));
}
for (Database.SaveResult saved : Database.insert(lines, false)) {
    System.assertEquals(false, saved.isSuccess());
    System.assertEquals(2, saved.getErrors().size());
    for (Database.Error error : saved.getErrors()) {
        System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, error.getStatusCode());
        System.assertEquals(new List<String>{'PricebookEntryId'}, error.getFields());
    }
}

lines[0].WorkOrderId = firstOrder.Id;
lines[1].WorkTypeId = firstOrder.Id;
try {
    insert lines;
    System.assert(false, 'Expected incorrect WorkType reference type');
} catch (DmlException error) {
    System.assertEquals(1, error.getNumDml());
    System.assertEquals(1, error.getDmlIndex(0));
    System.assertEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(error.getDmlStatusCode(0)));
    System.assertEquals(new List<String>{'WorkTypeId'}, error.getDmlFieldNames(0));
}
Database.SaveResult control = Database.insert(new WorkOrderLineItem(WorkOrderId=firstOrder.Id,
    PricebookEntryId=standardEntry.Id, WorkTypeId=firstOrder.Id), false);
System.assertEquals(false, control.isSuccess());
System.assertEquals(1, control.getErrors().size());
System.assertEquals(StatusCode.FIELD_INTEGRITY_EXCEPTION, control.getErrors()[0].getStatusCode());
System.assertEquals(new List<String>{'WorkTypeId'}, control.getErrors()[0].getFields());
