@IsTest
private class HeapChildQuery {
    @IsTest static void emptyCase() {
        Account p = new Account(Name='abc'); insert p; insert new List<Contact>{new Contact(LastName='q', AccountId=p.Id)};
        Integer before = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void children1() {
        Account p = new Account(Name='abc'); insert p; insert new List<Contact>{new Contact(LastName='q', AccountId=p.Id)};
        Integer before = Limits.getHeapSize();
        List<Account> a = [SELECT Id, (SELECT Id FROM Contacts) FROM Account];
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + a[0].Contacts.size());
    }

    @IsTest static void children2() {
        Account p = new Account(Name='abc'); insert p; insert new List<Contact>{new Contact(LastName='q', AccountId=p.Id), new Contact(LastName='q', AccountId=p.Id)};
        Integer before = Limits.getHeapSize();
        List<Account> a = [SELECT Id, (SELECT Id FROM Contacts) FROM Account];
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + a[0].Contacts.size());
    }

    @IsTest static void children3() {
        Account p = new Account(Name='abc'); insert p; insert new List<Contact>{new Contact(LastName='q', AccountId=p.Id), new Contact(LastName='q', AccountId=p.Id), new Contact(LastName='q', AccountId=p.Id)};
        Integer before = Limits.getHeapSize();
        List<Account> a = [SELECT Id, (SELECT Id FROM Contacts) FROM Account];
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + a[0].Contacts.size());
    }

    @IsTest static void passCheck() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);


    }
}
