Savepoint baseline = Database.setSavepoint();
Product2 product = new Product2(Name='Birch Inventory Product');
insert product;
Schema.Location branch = new Schema.Location(Name='Birch Branch', LocationType='Site');
insert branch;
Schema.Location warehouse = new Schema.Location(Name='Birch Depot', LocationType='Warehouse', IsInventoryLocation=true);
insert warehouse;
ProductServiceCampaign campaign = new ProductServiceCampaign(
    ProductServiceCampaignName='Birch Campaign', StartDate=Date.today(), Type='Service', Status='New');
insert campaign;
List<Database.SaveResult> results = new List<Database.SaveResult>{
    Database.insert(new ProductItem(Product2Id=product.Id, LocationId=branch.Id, QuantityOnHand=1), false),
    Database.insert(new ProductServiceCampaignItem(ProductServiceCampaignId=campaign.Id,
        AssetId=null, SerializedProductId=null, Product2Id=null), false),
    Database.insert(new ProductItem(Product2Id=product.Id, LocationId=warehouse.Id, QuantityOnHand=1), false),
    Database.insert(new ProductServiceCampaignItem(ProductServiceCampaignId=campaign.Id,
        Product2Id=product.Id), false)
};
List<String> labels = new List<String>{'inventory-flag-omitted', 'campaign-explicit-nulls', 'inventory-flag-true-control', 'campaign-product-control'};
for (Integer i=0; i<results.size(); i++) {
    if (results[i].isSuccess()) System.debug('R5G2|18|' + labels[i] + '|success');
    for (Database.Error failure : results[i].getErrors()) {
        System.debug('R5G2|18|' + labels[i] + '|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
Database.rollback(baseline);
