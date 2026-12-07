Product2 ordinary = new Product2(Name = 'Ordinary product', IsSerialized = false);
Product2 serialized = new Product2(Name = 'Serialized product', IsSerialized = true);
insert new List<Product2>{ordinary, serialized};
Database.SaveResult outcome = Database.insert(new SerializedProduct(
    Product2Id = ordinary.Id, SerialNumber = 'ordinary-1'
), false);
System.assert(Database.insert(new SerializedProduct(
    Product2Id = serialized.Id, SerialNumber = 'serial-1'
), false).isSuccess());
