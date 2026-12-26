@IsTest
private class ShrQueriedT {
    @IsTest
    static void soql() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows();
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows[0], rows[1]) + '');
    }
    @IsTest
    static void dynamic() {
        Account parent = ShrRun.stored();
        List<Contact> rows = Database.query('SELECT Id, Account.Name FROM Contact WHERE AccountId = \'' + parent.Id + '\' ORDER BY LastName');
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows[0], rows[1]) + '');
    }
    @IsTest
    static void dynamicSObjects() {
        Account parent = ShrRun.stored();
        List<SObject> rows = Database.query('SELECT Id, Account.Name FROM Contact WHERE AccountId = \'' + parent.Id + '\' ORDER BY LastName');
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two((Contact) rows[0], (Contact) rows[1]) + '');
    }
    @IsTest
    static void locatorIterator() {
        Account parent = ShrRun.stored();
        Database.QueryLocatorIterator i = Database.getQueryLocator([SELECT Id, Account.Name FROM Contact WHERE AccountId = :parent.Id ORDER BY LastName]).iterator();
        Contact a = (Contact) i.next();
        Contact b = (Contact) i.next();
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void forLoop() {
        Account parent = ShrRun.stored();
        List<Contact> rows = new List<Contact>();
        for (Contact c : [SELECT Id, Account.Name FROM Contact WHERE AccountId = :parent.Id ORDER BY LastName]) {
            rows.add(c);
        }
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows[0], rows[1]) + '');
    }
    @IsTest
    static void mapOfRows() {
        Account parent = ShrRun.stored();
        Map<Id, Contact> rows = new Map<Id, Contact>([SELECT Id, Account.Name FROM Contact WHERE AccountId = :parent.Id ORDER BY LastName]);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows.values()[0], rows.values()[1]) + '');
    }
    @IsTest
    static void childList() {
        Account parent = ShrRun.stored();
        Account found = [SELECT Id, Name, (SELECT Id, Account.Name FROM Contacts ORDER BY LastName) FROM Account WHERE Id = :parent.Id];
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(found.Contacts[0], found.Contacts[1]) + '');
    }
    @IsTest
    static void twoQueries() {
        Account parent = ShrRun.stored();
        List<Contact> one = ShrRun.rows();
        List<Contact> other = ShrRun.rows();
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(one[0], other[0]) + '');
    }
    @IsTest
    static void rowClone() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows();
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows[0], rows[0].clone(true, false)) + '');
    }
    @IsTest
    static void rowDeepClone() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows();
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows[0], rows[0].clone(true, true)) + '');
    }
    @IsTest
    static void listDeepClone() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows().deepClone(true);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows[0], rows[1]) + '');
    }
    @IsTest
    static void batch() {
        Account parent = ShrRun.stored();
        Test.startTest();
        Database.executeBatch(new ShrBatch());
        Test.stopTest();
        System.assert(false, 'ROWS\ntwo: ' + String.join(ShrRun.log, ' | '));
    }
    @IsTest
    static void inTrigger() {
        Account parent = ShrRun.stored();
        ShrTriggerRows.active = true;
        update [SELECT Id FROM Contact WHERE AccountId = :parent.Id];
        System.assert(false, 'ROWS\ntwo: ' + String.join(ShrRun.log, ' | '));
    }
    @IsTest
    static void queueable() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows();
        Test.startTest();
        System.enqueueJob(new ShrQueue(rows, rows[0].Account));
        Test.stopTest();
        System.assert(false, 'ROWS\ntwo in the job: ' + String.join(ShrRun.log, ' | ') + '\ncaller: ' + rows[0].Account.Name + ' / ' + rows[1].Account.Name);
    }
    @IsTest
    static void queueableOneParent() {
        Account parent = new Account(Name = 'acc');
        List<Contact> rows = new List<Contact>{ new Contact(LastName = 'a', Account = parent), new Contact(LastName = 'b', Account = parent) };
        Test.startTest();
        System.enqueueJob(new ShrQueue(rows, parent));
        Test.stopTest();
        System.assert(false, 'ROWS\ntwo in the job: ' + String.join(ShrRun.log, ' | ') + '\ncaller: ' + parent.Name);
    }
    @IsTest
    static void childAndOuter() {
        Account parent = ShrRun.stored();
        Account found = [SELECT Id, Name, (SELECT Id, Account.Name FROM Contacts ORDER BY LastName) FROM Account WHERE Id = :parent.Id];
        Boolean one = found.Contacts[0].Account === found;
        found.Name = 'outer';
        System.assert(false, 'ROWS\none: ' + one + '\nchild: ' + found.Contacts[0].Account.Name + '\nread twice one: ' + (found.Contacts[0] === found.Contacts[0]) + ' ' + (found.Contacts === found.Contacts));
    }
    @IsTest
    static void childOfClone() {
        Account parent = ShrRun.stored();
        Account found = [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName) FROM Account WHERE Id = :parent.Id];
        Account shallow = found.clone(true, false);
        Account deep = found.clone(true, true);
        String seen = 'ROWS\nshallow: size ' + shallow.Contacts.size() + '\ndeep: size ' + deep.Contacts.size();
        if (shallow.Contacts.size() > 0) {
            seen += ', one ' + (shallow.Contacts[0] === found.Contacts[0]);
            shallow.Contacts[0].LastName = 'by shallow';
        }
        if (deep.Contacts.size() > 0) {
            seen += ', one ' + (deep.Contacts[0] === found.Contacts[0]);
            deep.Contacts[0].LastName = 'by deep';
        }
        System.assert(false, seen + '\noriginal: ' + found.Contacts[0].LastName);
    }
    @IsTest
    static void owner() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows();
        Boolean one = rows[0].Owner === rows[1].Owner;
        rows[0].Owner.put('LastName', 'changed');
        System.assert(false, 'ROWS\none: ' + one + '\nother row: ' + (rows[1].Owner.isSet('LastName') ? String.valueOf(rows[1].Owner.get('LastName')) : 'not set') + '\nown row: ' + rows[0].Owner.get('LastName'));
    }
    @IsTest
    static void grandParent() {
        Account top = new Account(Name = 'top');
        insert top;
        insert new List<Account>{ new Account(Name = 'm1', ParentId = top.Id), new Account(Name = 'm2', ParentId = top.Id) };
        List<Account> mids = [SELECT Id, Parent.Name FROM Account WHERE ParentId = :top.Id ORDER BY Name];
        insert new List<Contact>{ new Contact(LastName = 'a', AccountId = mids[0].Id), new Contact(LastName = 'b', AccountId = mids[1].Id), new Contact(LastName = 'c', AccountId = mids[1].Id) };
        List<Contact> rows = [SELECT Id, Account.Name, Account.Parent.Name FROM Contact WHERE Account.ParentId = :top.Id ORDER BY LastName];
        String seen = 'ROWS\na and b one top: ' + (rows[0].Account.Parent === rows[1].Account.Parent) + '\nb and c one top: ' + (rows[1].Account.Parent === rows[2].Account.Parent);
        rows[0].Account.Parent.Name = 'changed';
        rows[1].Account.Parent.Name = 'changed b';
        System.assert(false, seen + '\ntops: ' + rows[0].Account.Parent.Name + ' / ' + rows[1].Account.Parent.Name + ' / ' + rows[2].Account.Parent.Name);
    }
    @IsTest
    static void fieldsMap() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows();
        Account got = (Account) rows[0].getPopulatedFieldsAsMap().get('Account');
        Boolean one = got === rows[0].Account;
        got.Name = 'changed';
        System.assert(false, 'ROWS\none: ' + one + '\nrow: ' + rows[0].Account.Name + '\nother row: ' + rows[1].Account.Name);
    }
    @IsTest
    static void updateOfShared() {
        Account parent = ShrRun.stored();
        List<Contact> rows = ShrRun.rows();
        rows[0].Account.Name = 'by row';
        update rows[1].Account;
        System.assert(false, 'ROWS\nstored: ' + [SELECT Name FROM Account WHERE Id = :parent.Id].Name);
    }
    @IsTest
    static void forLoopChunks() {
        Account parent = ShrRun.stored();
        List<Contact> rows;
        for (List<Contact> chunk : [SELECT Id, Account.Name FROM Contact WHERE AccountId = :parent.Id ORDER BY LastName]) {
            rows = chunk;
        }
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(rows[0], rows[1]) + '');
    }
}
