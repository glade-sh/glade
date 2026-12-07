Product2 product = new Product2(Name='Direct product', IsActive=true);
insert product;
WorkOrder orderRecord = new WorkOrder(Subject='Work order');
insert orderRecord;
List<Database.SaveResult> results = Database.insert(new List<WorkOrderLineItem>{
    new WorkOrderLineItem(WorkOrderId=orderRecord.Id, Product2Id=null),
    new WorkOrderLineItem(WorkOrderId=orderRecord.Id, Product2Id=product.Id)
}, false);
