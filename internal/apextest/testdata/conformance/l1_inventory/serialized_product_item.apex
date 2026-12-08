Product2 first = new Product2(Name = 'First serialized product', IsSerialized = true);
Product2 second = new Product2(Name = 'Second serialized product', IsSerialized = true);
insert new List<Product2>{first, second};
Schema.Location warehouse = new Schema.Location(Name = 'Warehouse', LocationType = 'Warehouse', IsInventoryLocation = true);
insert warehouse;
ProductItem item = new ProductItem(Product2Id = first.Id, LocationId = warehouse.Id, QuantityOnHand = 0);
insert item;
Database.SaveResult outcome = Database.insert(new SerializedProduct(
    Product2Id = second.Id, ProductItemId = item.Id, SerialNumber = 'wrong-product-1'
), false);
System.assert(Database.insert(new SerializedProduct(
    Product2Id = first.Id, ProductItemId = item.Id, SerialNumber = 'matching-product-1'
), false).isSuccess());
