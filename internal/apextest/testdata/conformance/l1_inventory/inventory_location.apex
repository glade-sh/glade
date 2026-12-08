Product2 product = new Product2(Name = 'Inventory product');
insert product;
Schema.Location office = new Schema.Location(Name = 'Office', LocationType = 'Site', IsInventoryLocation = false);
Schema.Location warehouse = new Schema.Location(Name = 'Warehouse', LocationType = 'Warehouse', IsInventoryLocation = true);
insert new List<Schema.Location>{office, warehouse};
Database.SaveResult outcome = Database.insert(new ProductItem(
    Product2Id = product.Id, LocationId = office.Id, QuantityOnHand = 1
), false);
System.assert(Database.insert(new ProductItem(
    Product2Id = product.Id, LocationId = warehouse.Id, QuantityOnHand = 1
), false).isSuccess());
