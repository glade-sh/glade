Savepoint mark = Database.setSavepoint();
Account a = new Account(Name='Primary');
Account b = new Account(Name='Other');
insert new List<Account>{a,b};
Contact probe = new Contact(LastName='Validation', AccountId=a.Id);
Database.SaveResult direct = Database.insert(probe, false);
System.debug('ACRVAL direct ' + direct.isSuccess());
if (direct.isSuccess()) {
    Database.SaveResult indirect = Database.insert(new AccountContactRelation(AccountId=b.Id, ContactId=probe.Id), false);
    System.debug('ACRVAL indirect ' + indirect.isSuccess() + ':' + indirect.getErrors()[0].getStatusCode());
    System.debug('ACRVAL remaining ' + [SELECT count() FROM AccountContactRelation WHERE ContactId=:probe.Id AND IsDirect=true]);
}
Database.rollback(mark);
