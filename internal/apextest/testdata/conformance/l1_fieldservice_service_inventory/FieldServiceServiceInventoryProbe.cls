@IsTest
private class FieldServiceServiceInventoryProbe {
    @IsTest static void campaignItemRequiresTarget() {
        ProductServiceCampaign campaign = new ProductServiceCampaign(
            ProductServiceCampaignName='Service campaign', StartDate=Date.today(), Type='Service');
        insert campaign;
        observe(Database.insert(new ProductServiceCampaignItem(
            ProductServiceCampaignId=campaign.Id), false));
    }

    @IsTest static void warrantyRequiresCoverage() {
        WarrantyTerm term = new WarrantyTerm(WarrantyTermName='Standard warranty',
            EffectiveStartDate='Purchase Date', WarrantyDuration=1, WarrantyType='Standard',
            WarrantyUnitOfTime='Years');
        insert term;
        observe(Database.insert(new ProductWarrantyTerm(WarrantyTermId=term.Id), false));
    }

    @IsTest static void serialNumberRequiresSerializedProduct() {
        Product2 product = new Product2(Name='Ordinary product', IsSerialized=false);
        insert product;
        observe(Database.insert(new SerializedProduct(Product2Id=product.Id, SerialNumber='PN-1'), false));
    }

    @IsTest static void serialNumberProductMustMatchItem() {
        Product2 itemProduct = new Product2(Name='Inventory product', IsSerialized=true);
        Product2 differentProduct = new Product2(Name='Different serialized product', IsSerialized=true);
        insert new List<Product2>{itemProduct, differentProduct};
        SObject site = Schema.getGlobalDescribe().get('Location').newSObject();
        site.put('Name', 'Inventory location');
        site.put('IsInventoryLocation', true);
        insert site;
        ProductItem item = new ProductItem(Product2Id=itemProduct.Id,
            LocationId=(Id)site.get('Id'), QuantityOnHand=0);
        insert item;
        observe(Database.insert(new SerializedProduct(Product2Id=differentProduct.Id,
            ProductItemId=item.Id, SerialNumber='PN-2'), false));
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
