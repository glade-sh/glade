Savepoint mark = Database.setSavepoint();
Account a = new Account(Name='PrimaryForFailure');
insert a;
try {
    insert new List<Contact>{new Contact(LastName='PrivateFirst'), new Contact(LastName='ThrowFromRelationship', AccountId=a.Id)};
    System.debug('ACRFAIL success');
} catch (DmlException e) {
    System.debug('ACRFAIL error ' + e.getNumDml() + ':' + e.getDmlIndex(0) + ':' + e.getDmlStatusCode(0) + ':' + e.getDmlMessage(0).contains('Intentional relationship trigger failure') + ':' + (e.getDmlId(0) == null));
}
System.debug('ACRFAIL remain ' + [SELECT count() FROM Contact WHERE LastName IN ('PrivateFirst','ThrowFromRelationship')]);
Database.rollback(mark);
