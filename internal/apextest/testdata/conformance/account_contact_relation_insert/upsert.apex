Savepoint s = Database.setSavepoint();
Account a = new Account(Name='A'); insert a;
Contact c = new Contact(LastName='Keep',AccountId=a.Id);
upsert c;
System.debug('OBS parent '+[SELECT Description FROM Account WHERE Id=:a.Id].Description);
Database.rollback(s);