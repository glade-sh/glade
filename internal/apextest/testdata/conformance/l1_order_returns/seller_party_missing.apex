Database.SaveResult outcome = Database.insert(new Seller(Name = 'Seller without party'), false);
Individual party = new Individual(LastName = 'Seller party');
insert party;
System.assert(Database.insert(new Seller(Name = 'Seller with party', PartyId = party.Id), false).isSuccess());
