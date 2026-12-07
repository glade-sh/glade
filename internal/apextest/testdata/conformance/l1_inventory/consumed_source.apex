Id workOrder = '0WO000000000001';
Database.SaveResult outcome = Database.insert(new ProductConsumed(WorkOrderId = workOrder, QuantityConsumed = 1), false);
