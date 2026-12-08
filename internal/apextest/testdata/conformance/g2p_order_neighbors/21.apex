Savepoint baseline = Database.setSavepoint();
Account customer = new Account(Name='Juniper Account');
insert customer;
Product2 product = new Product2(Name='Juniper Product', IsActive=true);
Pricebook2 pricebook = new Pricebook2(Name='Juniper Prices', IsActive=true);
insert product;
insert pricebook;
insert new PricebookEntry(Pricebook2Id=[SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1].Id,
    Product2Id=product.Id, IsActive=true, UnitPrice=10);
PricebookEntry price = new PricebookEntry(Pricebook2Id=pricebook.Id, Product2Id=product.Id, IsActive=true, UnitPrice=10);
insert price;
Order current = new Order(AccountId=customer.Id, EffectiveDate=Date.today(), Status='Draft', Pricebook2Id=pricebook.Id);
insert current;
insert new OrderItem(OrderId=current.Id, PricebookEntryId=price.Id, Quantity=1, UnitPrice=10);
current.Status='Activated';
update current;
List<SObject> patches = new List<SObject>{new Order(Id=current.Id, AccountId=null)};
List<String> names = new List<String>{'activated-order'};
Schema.SObjectType sellerType = Schema.getGlobalDescribe().get('Seller');
if (sellerType == null) {
    System.debug('R5G2|21|seller|unavailable');
} else {
    Individual sellerParty = new Individual(LastName='Juniper Party');
    insert sellerParty;
    SObject merchant = sellerType.newSObject();
    merchant.put('Name', 'Juniper Seller');
    merchant.put('PartyId', sellerParty.Id);
    insert merchant;
    SObject merchantPatch = sellerType.newSObject(merchant.Id);
    merchantPatch.put('PartyId', null);
    patches.add(merchantPatch);
    names.add('seller');
}
for (Integer i=0; i<patches.size(); i++) {
    Database.SaveResult updated = Database.update(patches[i], false);
    if (updated.isSuccess()) System.debug('R5G2|21|' + names[i] + '-update|success');
    for (Database.Error failure : updated.getErrors()) {
        System.debug('R5G2|21|' + names[i] + '-update|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
    Database.UpsertResult upserted = Database.upsert(patches[i], false);
    if (upserted.isSuccess()) System.debug('R5G2|21|' + names[i] + '-upsert|success');
    for (Database.Error failure : upserted.getErrors()) {
        System.debug('R5G2|21|' + names[i] + '-upsert|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
Database.SaveResult seed = Database.insert(new Order(AccountId=null, EffectiveDate=Date.today(), Status='Draft'), false);
if (seed.isSuccess()) {
    Order emptyPatch = new Order(Id=seed.getId(), AccountId=null);
    Database.SaveResult cleared = Database.update(emptyPatch, false);
    Database.UpsertResult upserted = Database.upsert(emptyPatch, false);
    for (Database.Error failure : cleared.getErrors()) {
        System.debug('R5G2|21|already-null-update|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
    for (Database.Error failure : upserted.getErrors()) {
        System.debug('R5G2|21|already-null-upsert|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
    if (cleared.isSuccess()) System.debug('R5G2|21|already-null-update|success');
    if (upserted.isSuccess()) System.debug('R5G2|21|already-null-upsert|success');
} else {
    for (Database.Error failure : seed.getErrors()) {
        System.debug('R5G2|21|already-null-setup|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
Database.rollback(baseline);
