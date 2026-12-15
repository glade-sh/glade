Id book = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
update new Pricebook2(Id=book, IsActive=true);
Product2 product = new Product2(Name='G244 Price Fixture', IsActive=true);
insert product;
PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id, UnitPrice=30, IsActive=true);
insert entry;
Opportunity deal = new Opportunity(Name='G244 Price Fixture', StageName='Prospecting', CloseDate=Date.today(), Pricebook2Id=book);
insert deal;
