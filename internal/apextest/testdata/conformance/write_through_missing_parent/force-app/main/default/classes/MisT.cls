@IsTest
private class MisT {
    static Account top;
    static Account stored(Boolean parent) {
        top = new Account(Name = 'top');
        insert top;
        Account a = new Account(Name = 'one', ParentId = parent ? top.Id : null);
        insert a;
        return a;
    }
    static void queried(Boolean parent, String fields) {
        Account a = stored(parent);
        String rows = 'ROWS';
        for (String what : MisRun.OPS) {
            Account q = Database.query('SELECT ' + fields + ' FROM Account WHERE Name = \'one\'');
            rows += '\n' + what + ': ' + MisRun.op(what, q);
        }
        System.assert(false, rows);
    }
    static void triggered(Boolean parent, String place) {
        Account a = stored(parent);
        String rows = 'ROWS';
        for (String what : MisRun.OPS) {
            MisTriggerRows.place = place;
            MisTriggerRows.what = what;
            String thrown = '';
            Account b = new Account(Name = 'fired', ParentId = parent ? top.Id : null);
            try {
                if (place.endsWith('insert')) {
                    insert b;
                } else {
                    a.Site = what;
                    update a;
                }
            } catch (Exception e) {
                thrown = ' save ' + e.getTypeName();
            }
            MisTriggerRows.place = null;
            rows += '\n' + what + ': ' + MisTriggerRows.seen + thrown;
        }
        System.assert(false, rows + '\nstored: parent still ' + [SELECT Name FROM Account WHERE Id = :top.Id].Name + ', ' + [SELECT COUNT() FROM Account WHERE Name IN ('x', 'new')] + ' records x or new');
    }
    @IsTest
    static void made() {
        String rows = 'ROWS';
        for (String what : MisRun.OPS) {
            rows += '\n' + what + ': ' + MisRun.op(what, new Account(Name = 'one'));
        }
        System.assert(false, rows);
    }
    @IsTest
    static void madeWithId() {
        String rows = 'ROWS';
        for (String what : MisRun.OPS) {
            rows += '\n' + what + ': ' + MisRun.op(what, new Account(Name = 'one', ParentId = '001000000000001AAA'));
        }
        System.assert(false, rows);
    }
    @IsTest
    static void madeWithParent() {
        String rows = 'ROWS';
        for (String what : MisRun.OPS) {
            rows += '\n' + what + ': ' + MisRun.op(what, new Account(Name = 'one', Parent = new Account(Name = 'up')));
        }
        System.assert(false, rows);
    }
    @IsTest
    static void madeWithNullParent() {
        String rows = 'ROWS';
        for (String what : MisRun.OPS) {
            rows += '\n' + what + ': ' + MisRun.op(what, new Account(Name = 'one', Parent = (Account) null));
        }
        System.assert(false, rows);
    }
    @IsTest
    static void queriedNameParentEmpty() {
        queried(false, 'Id, Name');
    }
    @IsTest
    static void queriedParentIdParentEmpty() {
        queried(false, 'Id, Name, ParentId');
    }
    @IsTest
    static void queriedParentNameParentEmpty() {
        queried(false, 'Id, Name, Parent.Name');
    }
    @IsTest
    static void queriedParentParentNameParentEmpty() {
        queried(false, 'Id, Name, Parent.Parent.Name');
    }
    @IsTest
    static void beforeInsertParentEmpty() {
        triggered(false, 'before insert');
    }
    @IsTest
    static void afterInsertParentEmpty() {
        triggered(false, 'after insert');
    }
    @IsTest
    static void beforeUpdateParentEmpty() {
        triggered(false, 'before update');
    }
    @IsTest
    static void afterUpdateParentEmpty() {
        triggered(false, 'after update');
    }
    @IsTest
    static void queriedNameParentSet() {
        queried(true, 'Id, Name');
    }
    @IsTest
    static void queriedParentIdParentSet() {
        queried(true, 'Id, Name, ParentId');
    }
    @IsTest
    static void queriedParentNameParentSet() {
        queried(true, 'Id, Name, Parent.Name');
    }
    @IsTest
    static void queriedParentParentNameParentSet() {
        queried(true, 'Id, Name, Parent.Parent.Name');
    }
    @IsTest
    static void beforeInsertParentSet() {
        triggered(true, 'before insert');
    }
    @IsTest
    static void afterInsertParentSet() {
        triggered(true, 'after insert');
    }
    @IsTest
    static void beforeUpdateParentSet() {
        triggered(true, 'before update');
    }
    @IsTest
    static void afterUpdateParentSet() {
        triggered(true, 'after update');
    }
    @IsTest
    static void customParent() {
        String rows = 'ROWS';
        {
            String r = 'done';
            Miss__c c = new Miss__c(Name = 'one');
            try {
                r = 'got ' + c.Other__r.Name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nread: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Miss__c c = new Miss__c(Name = 'one');
            try {
                c.Other__r.Name = 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nwrite: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Miss__c c = new Miss__c(Name = 'one');
            try {
                c.Other__r.Other__r.Name = 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nwrite two up: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Miss__c c = new Miss__c(Name = 'one');
            try {
                c.Other__r.Text__c = 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nwrite a custom field: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Miss__c c = new Miss__c(Name = 'one');
            try {
                c.Other__r.Name += 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nplus: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Miss__c c = new Miss__c(Name = 'one');
            try {
                c.Other__r.put('Name', 'x');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nput through: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Miss__c c = new Miss__c(Name = 'one');
            try {
                c.Other__r = new Miss__c(Name = 'new');
                c.Other__r.Name = 'x';
                r = c.Other__r.Name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nparent assigned, then write: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void contactWithoutAccount() {
        String rows = 'ROWS';
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one');
            try {
                r = 'got ' + c.Account.Name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nread: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one');
            try {
                c.Account.Name = 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nwrite: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one');
            try {
                c.Account.Parent.Name = 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nwrite two up: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one');
            try {
                c.Account.Name += 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nplus: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one');
            try {
                c.Account.put('Name', 'x');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nput through: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one');
            try {
                c.Owner.put('LastName', 'x');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nowner: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one');
            try {
                c.Account = new Account(Name = 'new');
                c.Account.Name = 'x';
                r = c.Account.Name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nparent assigned, then write: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void contactWithAccountId() {
        String rows = 'ROWS';
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one', AccountId = '001000000000001AAA');
            try {
                r = 'got ' + c.Account.Name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nread: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one', AccountId = '001000000000001AAA');
            try {
                c.Account.Name = 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nwrite: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one', AccountId = '001000000000001AAA');
            try {
                c.Account.Parent.Name = 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nwrite two up: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one', AccountId = '001000000000001AAA');
            try {
                c.Account.Name += 'x';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nplus: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one', AccountId = '001000000000001AAA');
            try {
                c.Account.put('Name', 'x');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nput through: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one', AccountId = '001000000000001AAA');
            try {
                c.Owner.put('LastName', 'x');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nowner: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        {
            String r = 'done';
            Contact c = new Contact(LastName = 'one', AccountId = '001000000000001AAA');
            try {
                c.Account = new Account(Name = 'new');
                c.Account.Name = 'x';
                r = c.Account.Name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nparent assigned, then write: ' + r + ' | ' + c.getPopulatedFieldsAsMap().keySet();
        }
        System.assert(false, rows);
    }
}
