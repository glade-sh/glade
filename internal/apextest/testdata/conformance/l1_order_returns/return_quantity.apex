Id returnOrder = '2oN000000000001';
Product2 product = new Product2(Name = 'Returned product');
insert product;
Database.SaveResult outcome = Database.insert(new ReturnOrderLineItem(
    ReturnOrderId = returnOrder, Product2Id = product.Id, QuantityReturned = 0
), false);
System.assert(Database.insert(new ReturnOrderLineItem(
    ReturnOrderId = returnOrder, Product2Id = product.Id, QuantityReturned = 1
), false).isSuccess());
