Account a = new Account(Name='Primary');
insert a;
Integer originalStatements = Limits.getDmlStatements();
Integer originalRows = Limits.getDmlRows();
Contact probe = new Contact(LastName='Limit', AccountId=a.Id);
insert probe;
System.debug('ACRLIMIT first ' + (Limits.getDmlStatements() - originalStatements) + ':' + (Limits.getDmlRows() - originalRows));
for (Integer i = Limits.getDmlStatements(); i < 149; i++) {
    insert new Account(Name='Ordinary');
}
Integer before = Limits.getDmlRows();
Contact atLimit = new Contact(LastName='AtLimit', AccountId=a.Id);
insert atLimit;
System.debug('ACRLIMIT threshold ' + Limits.getDmlStatements() + ':' + (Limits.getDmlRows() - before) + ':' + [SELECT count() FROM AccountContactRelation WHERE ContactId=:atLimit.Id]);
