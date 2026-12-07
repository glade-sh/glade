@IsTest
private class ACRLifecycleTest {
    @IsTest static void observe() {
        Savepoint mark = Database.setSavepoint();
        Account a = new Account(Name='Old');
        Account b = new Account(Name='New');
        Account c = new Account(Name='Related');
        insert new List<Account>{a, b, c};
        Contact con = new Contact(LastName='Probe', AccountId=a.Id);
        insert con;
        Id oldRelation = [SELECT Id FROM AccountContactRelation WHERE ContactId=:con.Id AND AccountId=:a.Id].Id;
        con.AccountId = b.Id;
        update con;
        List<String> first = new List<String>();
        for (AccountContactRelation rel : [SELECT Id, Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:con.Id ORDER BY Account.Name]) {
            first.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null) + ':' + (rel.Id == oldRelation));
        }
        System.assertEquals('New:true:true:false:false,Old:false:true:false:true', String.join(first, ','));
        AccountContactRelation other = new AccountContactRelation(ContactId=con.Id, AccountId=c.Id, IsActive=true);
        insert other;
        con.AccountId = c.Id;
        update con;
        List<String> second = new List<String>();
        for (AccountContactRelation rel : [SELECT Id, Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:con.Id ORDER BY Account.Name]) {
            second.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null) + ':' + (rel.Id == other.Id));
        }
        System.assertEquals('New:false:true:false:false,Old:false:true:false:false,Related:true:true:false:true', String.join(second, ','));
        con.AccountId = null;
        try {
            update con;
            List<String> third = new List<String>();
            for (AccountContactRelation rel : [SELECT Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:con.Id ORDER BY Account.Name]) {
                third.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null));
            }
            System.assert(false, 'Clearing a contact with indirect relations must fail');
        } catch (DmlException e) {
            System.assertEquals('CANNOT_REPARENT_RECORD', e.getDmlStatusCode(0));
        }
        Contact isolated = new Contact(LastName='Isolated', AccountId=a.Id);
        insert isolated;
        isolated.AccountId = null;
        try {
            update isolated;
            List<String> fourth = new List<String>();
            for (AccountContactRelation rel : [SELECT Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:isolated.Id ORDER BY Account.Name]) {
                fourth.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null));
            }
            System.assertEquals(0, fourth.size());
        } catch (DmlException e) {
            System.assert(false, 'Clearing a contact with only a direct relation must succeed');
        }
        Database.rollback(mark);
    }
    @IsTest static void limits() {
        Account a = new Account(Name='Primary');
        insert a;
        Integer originalStatements = Limits.getDmlStatements();
        Integer originalRows = Limits.getDmlRows();
        Contact probe = new Contact(LastName='Limit', AccountId=a.Id);
        insert probe;
        System.assertEquals(1, Limits.getDmlStatements() - originalStatements);
        System.assertEquals(1, Limits.getDmlRows() - originalRows);
        for (Integer i = Limits.getDmlStatements(); i < 149; i++) {
            insert new Account(Name='Ordinary');
        }
        Integer before = Limits.getDmlRows();
        Contact atLimit = new Contact(LastName='AtLimit', AccountId=a.Id);
        insert atLimit;
        System.assertEquals(150, Limits.getDmlStatements());
        System.assertEquals(1, Limits.getDmlRows() - before);
        System.assertEquals(1, [SELECT count() FROM AccountContactRelation WHERE ContactId=:atLimit.Id]);
    }
}
