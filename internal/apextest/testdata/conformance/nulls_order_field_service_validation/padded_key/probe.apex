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

for (String key : new List<String>{'one🚀 ', 'four🚀 '}) {
    List<WorkOrderLineItem> lines = new List<WorkOrderLineItem>{
        new WorkOrderLineItem(WorkOrderId=secondOrder.Id),
        new WorkOrderLineItem(WorkOrderId=firstOrder.Id, PricebookEntryId=foreignEntry.Id, Token__c=key)
    };
    List<String> observed = new List<String>();
    for (Database.SaveResult saved : Database.insert(lines, false)) {
        observed.add(saved.isSuccess() ? 'ok' : String.valueOf(saved.getErrors()[0].getStatusCode()));
    }
    observed.add(String.valueOf([SELECT count() FROM WorkOrderLineItem WHERE WorkOrderId IN :new Set<Id>{firstOrder.Id,secondOrder.Id}]));
    System.debug('PRICEBOOK|' + JSON.serialize(observed));
}
