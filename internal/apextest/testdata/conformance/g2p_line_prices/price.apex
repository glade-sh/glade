Id book = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id;
update new Pricebook2(Id=book, IsActive=true);
Product2 product = new Product2(Name='G244 Price Fixture', IsActive=true);
insert product;
PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id, UnitPrice=30, IsActive=true);
insert entry;
Opportunity deal = new Opportunity(Name='G244 Price Fixture', StageName='Prospecting', CloseDate=Date.today(), Pricebook2Id=book);
insert deal;

List<String> values = new List<String>();
OpportunityLineItem line = new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=entry.Id, Quantity=2, UnitPrice=10);
insert line;
OpportunityLineItem saved = [SELECT UnitPrice, TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id];
values.add(JSON.serialize(saved.UnitPrice) + ',' + JSON.serialize(saved.TotalPrice));
OpportunityLineItem sample = new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=entry.Id, Quantity=2, UnitPrice=10, Description='G244 trigger API');
Database.SaveResult triggered = Database.insert(sample, false);
values.add(triggered.isSuccess() ? 'no-error' : triggered.getErrors()[0].getMessage().substringAfter('G244TRIGGER='));
List<OpportunityLineItem> changes = new List<OpportunityLineItem>{
    new OpportunityLineItem(Id=line.Id, UnitPrice=10, TotalPrice=26),
    new OpportunityLineItem(Id=line.Id, UnitPrice=9, TotalPrice=26),
    new OpportunityLineItem(Id=line.Id, UnitPrice=11),
    new OpportunityLineItem(Id=line.Id, TotalPrice=30),
    new OpportunityLineItem(Id=line.Id, UnitPrice=17, TotalPrice=32)
};
for (OpportunityLineItem change : changes) {
    Database.SaveResult result = Database.update(change, false);
    saved = [SELECT UnitPrice, TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id];
    values.add((result.isSuccess() ? 'OK' : String.valueOf(result.getErrors()[0].getStatusCode())) + ',' + JSON.serialize(saved.UnitPrice) + ',' + JSON.serialize(saved.TotalPrice));
}
Database.SaveResult invalid = Database.insert(new OpportunityLineItem(Quantity=2, UnitPrice=1),false);
values.add(invalid.isSuccess() ? 'OK' : String.valueOf(invalid.getErrors()[0].getStatusCode()));
System.assert(false,'G244DATA=' + String.join(values, '|') + '=END');
