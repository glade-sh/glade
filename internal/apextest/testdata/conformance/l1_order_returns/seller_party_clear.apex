Individual party = new Individual(LastName = 'Seller party');
insert party;
Database.SaveResult saved = Database.insert(
    new Seller(Name = 'Seller with party', PartyId = party.Id), false, AccessLevel.SYSTEM_MODE
);
System.assert(saved.isSuccess());
SObject patch = Schema.SObjectType.Seller.newSObject(saved.getId());
patch.put('PartyId', null);
Database.SaveResult outcome = Database.update(patch, false, AccessLevel.SYSTEM_MODE);
