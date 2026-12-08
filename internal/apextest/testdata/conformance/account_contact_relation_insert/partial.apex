Savepoint s = Database.setSavepoint(); Account a = new Account(Name='A'); insert a;
List<Database.SaveResult> saved = Database.insert(new List<Contact>{new Contact(LastName='Reject',AccountId=a.Id),new Contact(LastName='Keep',AccountId=a.Id)},false);
for(Database.SaveResult r : saved){ System.debug('OBS saved '+r.isSuccess()); if(!r.isSuccess()){Database.Error e=r.getErrors()[0];System.debug('OBS fail '+e.getStatusCode()+' '+e.getMessage()+' '+e.getFields());}}
System.debug('OBS contacts '+[SELECT COUNT() FROM Contact WHERE AccountId=:a.Id]);
System.debug('OBS rel '+[SELECT COUNT() FROM AccountContactRelation WHERE AccountId=:a.Id]);
Database.rollback(s);