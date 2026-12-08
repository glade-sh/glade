ProductServiceCampaign campaign = new ProductServiceCampaign(
    ProductServiceCampaignName = 'Repair campaign', StartDate = Date.today(), Type = 'Service', Status = 'New'
);
insert campaign;
Database.SaveResult outcome = Database.insert(new ProductServiceCampaignItem(ProductServiceCampaignId = campaign.Id), false);
Product2 product = new Product2(Name = 'Campaign product');
insert product;
System.assert(Database.insert(new ProductServiceCampaignItem(
    ProductServiceCampaignId = campaign.Id, Product2Id = product.Id
), false).isSuccess());
