Savepoint s = Database.setSavepoint();
Account a = new Account(Name='A'); insert a;
Contact c = new Contact(LastName='C',AccountId=a.Id);
insert new List<Contact>{c,new Contact(LastName='D',AccountId=a.Id),new Contact(LastName='NoAccount')};
Database.SaveResult r = Database.insert(new AccountContactRelation(AccountId=a.Id,ContactId=c.Id),false);
if(!r.isSuccess()) { Database.Error e = r.getErrors()[0]; System.debug('OBS Error '+e.getStatusCode()+' '+e.getMessage()+' '+e.getFields()); }
Database.rollback(s);