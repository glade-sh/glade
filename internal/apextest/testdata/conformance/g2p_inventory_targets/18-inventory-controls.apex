Savepoint baseline = Database.setSavepoint();
Product2 product = new Product2(Name='Birch Inventory Product');
insert product;
Schema.Location branch = new Schema.Location(Name='Birch Branch', LocationType='Site');
insert branch;
Database.SaveResult outcome = Database.insert(
    new ProductItem(Product2Id=product.Id, LocationId=branch.Id, QuantityOnHand=1), false);
if (outcome.isSuccess()) System.debug('R5G2|18|inventory-flag-omitted|success');
for (Database.Error failure : outcome.getErrors()) {
    System.debug('R5G2|18|inventory-flag-omitted|' + failure.getStatusCode()
        + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
}
Schema.Location warehouse = new Schema.Location(Name='Birch Depot', LocationType='Warehouse', IsInventoryLocation=true);
insert warehouse;
Database.SaveResult accepted = Database.insert(
    new ProductItem(Product2Id=product.Id, LocationId=warehouse.Id, QuantityOnHand=1), false);
if (accepted.isSuccess()) System.debug('R5G2|18|inventory-flag-true-control|success');
for (Database.Error failure : accepted.getErrors()) {
    System.debug('R5G2|18|inventory-flag-true-control|' + failure.getStatusCode()
        + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
}
Database.rollback(baseline);
