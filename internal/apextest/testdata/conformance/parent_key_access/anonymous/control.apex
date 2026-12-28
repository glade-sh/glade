Account a=new Account(Name='Control');
insert as system a;
Contact c=new Contact(LastName='Control',AccountId=a.Id);
insert as system c;
System.assertEquals(a.Id,[SELECT AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE].AccountId);
System.assert(false,'linked');
