WorkOrder parent = new WorkOrder(Subject = 'Line item parent');
WorkOrder unrelated = new WorkOrder(Subject = 'Unrelated work order');
insert new List<WorkOrder>{parent, unrelated};
WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId = parent.Id);
insert line;
Product2 product = new Product2(Name = 'Consumed product');
insert product;
Schema.Location warehouse = new Schema.Location(Name = 'Warehouse', LocationType = 'Warehouse', IsInventoryLocation = true);
insert warehouse;
ProductItem item = new ProductItem(Product2Id = product.Id, LocationId = warehouse.Id, QuantityOnHand = 2);
insert item;
Database.SaveResult outcome = Database.insert(new ProductConsumed(
    WorkOrderId = unrelated.Id, WorkOrderLineItemId = line.Id, ProductItemId = item.Id, QuantityConsumed = 1
), false);
System.assert(Database.insert(new ProductConsumed(
    WorkOrderId = parent.Id, WorkOrderLineItemId = line.Id, ProductItemId = item.Id, QuantityConsumed = 1
), false).isSuccess());
