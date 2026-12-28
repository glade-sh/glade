Account a=new Account(Name='Control');
ParentKeySeed.save(new List<SObject>{a});
Contact c=new Contact(LastName='Control',AccountId=a.Id);
ParentKeySeed.save(new List<SObject>{c});
System.assertEquals(a.Id,[SELECT AccountId FROM Contact WHERE Id=:c.Id].AccountId);
System.assert(false,'linked');
