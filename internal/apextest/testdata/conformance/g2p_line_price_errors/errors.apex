Id book = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
update new Pricebook2(Id=book, IsActive=true);
Product2 product = new Product2(Name='G244 Price Fixture', IsActive=true);
insert product;
PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id, UnitPrice=30, IsActive=true);
insert entry;
Opportunity deal = new Opportunity(Name='G244 Price Fixture', StageName='Prospecting', CloseDate=Date.today(), Pricebook2Id=book);
insert deal;

OpportunityLineItem line = new OpportunityLineItem(OpportunityId=deal.Id,PricebookEntryId=entry.Id,Quantity=2,UnitPrice=10);
insert line;
Database.Error err = Database.update(new OpportunityLineItem(Id=line.Id,UnitPrice=17,TotalPrice=32),false).getErrors()[0];
Database.Error missing = Database.insert(new OpportunityLineItem(Quantity=2,UnitPrice=1),false).getErrors()[0];
List<Object> rows = new List<Object>{new List<Object>{err.getStatusCode(),err.getMessage(),err.getFields()},new List<Object>{missing.getStatusCode(),missing.getMessage(),missing.getFields()}};
System.assert(false,'G244DIAG='+JSON.serialize(rows)+'=END');
