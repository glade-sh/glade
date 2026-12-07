Savepoint initial = Database.setSavepoint();
Account parent = new Account(Name = 'Parent', Description = 'parent-initial');
Account linked = new Account(Name = 'Linked', Description = 'linked-initial');
Account control = new Account(Name = 'Control', Description = 'control-initial');
insert new List<Account>{parent, linked, control};
Set<Id> observedAccounts = new Set<Id>{parent.Id, linked.Id, control.Id};
for (Account a : [SELECT Name, Description FROM Account WHERE Id IN :observedAccounts ORDER BY Name]) {
    System.debug('ACR|initial|' + a.Name + '|' + a.Description);
}
Contact member = new Contact(LastName = 'Member', AccountId = parent.Id);
insert member;
for (String phase : new List<String>{'direct', 'indirect'}) {
    if (phase == 'indirect') {
        insert new AccountContactRelation(AccountId = linked.Id, ContactId = member.Id);
    }
    List<AccountContactRelation> rows = [SELECT AccountId, ContactId, IsDirect FROM AccountContactRelation WHERE ContactId = :member.Id];
    System.debug('ACR|' + phase + '|count|' + rows.size());
    for (AccountContactRelation row : rows) {
        String owner = row.AccountId == parent.Id ? 'Parent' : (row.AccountId == linked.Id ? 'Linked' : 'Other');
        System.debug('ACR|' + phase + '|row|' + owner + '|' + (row.ContactId == member.Id) + '|' + row.IsDirect);
    }
    for (Account a : [SELECT Name, Description FROM Account WHERE Id IN :observedAccounts ORDER BY Name]) {
        System.debug('ACR|' + phase + '|' + a.Name + '|' + a.Description);
    }
}
Database.SaveResult repeated = Database.insert(new AccountContactRelation(AccountId = linked.Id, ContactId = member.Id), false);
System.debug('ACR|duplicate|success|' + repeated.isSuccess());
if (!repeated.isSuccess()) {
    System.debug('ACR|duplicate|status|' + repeated.getErrors()[0].getStatusCode());
}
Database.rollback(initial);
