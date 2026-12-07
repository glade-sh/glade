Id book = '01s000000000001';
Opportunity opportunity = new Opportunity(
    Name = 'Opportunity with products', StageName = 'Prospecting', CloseDate = Date.today(), Pricebook2Id = book
);
insert opportunity;
Product2 product = new Product2(Name = 'Sale product', IsActive = true);
insert product;
PricebookEntry entry = new PricebookEntry(
    Pricebook2Id = book, Product2Id = product.Id, UnitPrice = 10, IsActive = true
);
insert entry;
Database.SaveResult outcome = Database.insert(new OpportunityLineItem(
    OpportunityId = opportunity.Id, PricebookEntryId = null, Quantity = 1, UnitPrice = 10
), false);
System.assert(Database.insert(new OpportunityLineItem(
    OpportunityId = opportunity.Id, PricebookEntryId = entry.Id, Quantity = 1, UnitPrice = 10
), false).isSuccess());
