@IsTest
private class RelationAccountTest {
    @IsTest static void observe() {
        List<String> actual = new List<String>();
        Savepoint initial = Database.setSavepoint();
        Account parent = new Account(Name = 'Parent', Description = 'parent-initial');
        Account linked = new Account(Name = 'Linked', Description = 'linked-initial');
        Account control = new Account(Name = 'Control', Description = 'control-initial');
        insert new List<Account>{parent, linked, control};
        Set<Id> observedAccounts = new Set<Id>{parent.Id, linked.Id, control.Id};
        for (Account a : [SELECT Name, Description FROM Account WHERE Id IN :observedAccounts ORDER BY Name]) {
            actual.add('initial|' + a.Name + '|' + a.Description);
        }
        Contact member = new Contact(LastName = 'Member', AccountId = parent.Id);
        insert member;
        for (String phase : new List<String>{'direct', 'indirect'}) {
            if (phase == 'indirect') {
                insert new AccountContactRelation(AccountId = linked.Id, ContactId = member.Id);
            }
            List<AccountContactRelation> rows = [SELECT AccountId, ContactId, IsDirect FROM AccountContactRelation WHERE ContactId = :member.Id];
            actual.add('' + phase + '|count|' + rows.size());
            for (AccountContactRelation row : rows) {
                String owner = row.AccountId == parent.Id ? 'Parent' : (row.AccountId == linked.Id ? 'Linked' : 'Other');
                actual.add('' + phase + '|row|' + owner + '|' + (row.ContactId == member.Id) + '|' + row.IsDirect);
            }
            for (Account a : [SELECT Name, Description FROM Account WHERE Id IN :observedAccounts ORDER BY Name]) {
                actual.add('' + phase + '|' + a.Name + '|' + a.Description);
            }
        }
        Database.SaveResult repeated = Database.insert(new AccountContactRelation(AccountId = linked.Id, ContactId = member.Id), false);
        actual.add('duplicate|success|' + repeated.isSuccess());
        if (!repeated.isSuccess()) {
            actual.add('duplicate|status|' + repeated.getErrors()[0].getStatusCode());
        }
        Database.rollback(initial);
        actual.sort();
        List<String> expected = new List<String>{
            'direct|Control|control-initial',
            'direct|Linked|linked-initial',
            'direct|Parent|direct',
            'direct|count|1',
            'direct|row|Parent|true|true',
            'duplicate|status|DUPLICATE_VALUE',
            'duplicate|success|false',
            'indirect|Control|control-initial',
            'indirect|Linked|indirect',
            'indirect|Parent|direct',
            'indirect|count|2',
            'indirect|row|Linked|true|false',
            'indirect|row|Parent|true|true',
            'initial|Control|control-initial',
            'initial|Linked|linked-initial',
            'initial|Parent|parent-initial'
        };
        System.assertEquals(expected, actual);
    }
}
