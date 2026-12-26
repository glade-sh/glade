@IsTest
private class WprTV62 {
    static Account up;
    static List<String> rows = new List<String>();
    static Contact made(String what) {
        if (up == null) {
            up = new Account(Name = 'up');
            insert up;
        }
        if (what == 'whole parent') {
            return new Contact(LastName = 'one', Account = up);
        } else if (what == 'queried parent') {
            return new Contact(LastName = 'one', Account = [SELECT Id, Name FROM Account WHERE Id = :up.Id]);
        } else if (what == 'queried parent, Id only') {
            return new Contact(LastName = 'one', Account = [SELECT Id FROM Account WHERE Id = :up.Id]);
        } else if (what == 'parent with the Id only') {
            return new Contact(LastName = 'one', Account = new Account(Id = up.Id));
        } else if (what == 'whole parent and AccountId') {
            return new Contact(LastName = 'one', Account = up, AccountId = up.Id);
        } else if (what == 'queried parent and AccountId') {
            return new Contact(LastName = 'one', Account = [SELECT Id, Name FROM Account WHERE Id = :up.Id], AccountId = up.Id);
        } else if (what == 'parent without an Id') {
            return new Contact(LastName = 'one', Account = new Account(Name = 'made'));
        } else if (what == 'parent without an Id and AccountId') {
            return new Contact(LastName = 'one', Account = new Account(Name = 'made'), AccountId = up.Id);
        }
        return null;
    }
    // record of an old contact that names another parent
    static Contact old(String what) {
        Contact c = new Contact(LastName = 'one');
        insert c;
        Contact again = made(what);
        again.Id = c.Id;
        return again;
    }
    static String save(Integer version, String how, Contact c) {
        if (version == 62) {
            return WprSaveV62.run(how, c);
        } else if (version == 63) {
            return WprSaveV63.run(how, c);
        } else if (version == 64) {
            return WprSaveV64.run(how, c);
        } else if (version == 65) {
            return WprSaveV65.run(how, c);
        } else if (version == 66) {
            return WprSaveV66.run(how, c);
        } else if (version == 67) {
            return WprSaveV67.run(how, c);
        } else if (version == 68) {
            return WprSaveV68.run(how, c);
        }
        return null;
    }
    static void row(String label, Integer version, String how, Contact c) {
        String r = save(version, how, c);
        String stored = 'nothing';
        for (Contact s : [SELECT Account.Name FROM Contact WHERE Id = :c.Id]) {
            stored = s.Account.Name;
        }
        rows.add(label + ': ' + r + ' | stored parent ' + stored);
    }
    static void done() {
        System.assert(false, 'ROWS\n' + String.join(rows, '\n'));
    }
    @IsTest
    static void insertWholeParent() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('whole parent'));
        }
        done();
    }
    @IsTest
    static void insertQueriedParent() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('queried parent'));
        }
        done();
    }
    @IsTest
    static void insertQueriedParentIdOnly() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('queried parent, Id only'));
        }
        done();
    }
    @IsTest
    static void insertParentWithTheIdOnly() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('parent with the Id only'));
        }
        done();
    }
    @IsTest
    static void insertWholeParentAndAccountid() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('whole parent and AccountId'));
        }
        done();
    }
    @IsTest
    static void insertQueriedParentAndAccountid() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('queried parent and AccountId'));
        }
        done();
    }
    @IsTest
    static void insertParentWithoutAnId() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('parent without an Id'));
        }
        done();
    }
    @IsTest
    static void insertParentWithoutAnIdAndAccountid() {
        for (Integer version : new List<Integer>{ 62, 63, 64, 65, 66, 67, 68 }) {
            row('insert by a class of ' + version, version, 'insert', made('parent without an Id and AccountId'));
        }
        done();
    }
    @IsTest
    static void statementsOf62() {
        for (String how : new List<String>{ 'insert', 'insert as user', 'insert as system', 'insert list', 'Database.insert(list, false)', 'Database.insert(list, true)', 'Database.insert user mode', 'Database.insert system mode', 'upsert', 'Database.upsert(list, false)' }) {
            row(how + ', new record', 62, how, made('queried parent'));
        }
        for (String how : new List<String>{ 'upsert', 'Database.upsert(list, false)', 'update', 'Database.update(list, false)' }) {
            row(how + ', old record', 62, how, old('queried parent'));
        }
        for (String how : new List<String>{ 'upsert', 'Database.upsert(list, false)', 'update', 'Database.update(list, false)' }) {
            row(how + ', old record with AccountId', 62, how, old('queried parent and AccountId'));
        }
        done();
    }
    @IsTest
    static void queriedContactSavedBy62() {
        made('whole parent');
        insert new Contact(LastName = 'q', AccountId = up.Id);
        Contact q = [SELECT Id, LastName, AccountId, Account.Name FROM Contact WHERE LastName = 'q'];
        row('queried with the parent', 62, 'update', q);
        q.Account.Name = 'changed';
        row('its parent changed', 62, 'update', q);
        Account other = new Account(Name = 'other');
        insert other;
        q.AccountId = other.Id;
        row('another AccountId assigned', 62, 'update', q);
        q.Account = other;
        row('another parent assigned', 62, 'update', q);
        q = [SELECT Id, LastName, Account.Name FROM Contact WHERE LastName = 'q'];
        q.Account = up;
        row('queried without AccountId, another parent assigned', 62, 'update', q);
        Contact copy = q.clone(false, false);
        row('clone of a queried contact', 62, 'insert', copy);
        done();
    }
    @IsTest
    static void statementsOf66() {
        for (String how : new List<String>{ 'insert', 'insert as user', 'insert as system', 'insert list', 'Database.insert(list, false)', 'Database.insert(list, true)', 'Database.insert user mode', 'Database.insert system mode', 'upsert', 'Database.upsert(list, false)' }) {
            row(how + ', new record', 66, how, made('queried parent'));
        }
        for (String how : new List<String>{ 'upsert', 'Database.upsert(list, false)', 'update', 'Database.update(list, false)' }) {
            row(how + ', old record', 66, how, old('queried parent'));
        }
        for (String how : new List<String>{ 'upsert', 'Database.upsert(list, false)', 'update', 'Database.update(list, false)' }) {
            row(how + ', old record with AccountId', 66, how, old('queried parent and AccountId'));
        }
        done();
    }
    @IsTest
    static void queriedContactSavedBy66() {
        made('whole parent');
        insert new Contact(LastName = 'q', AccountId = up.Id);
        Contact q = [SELECT Id, LastName, AccountId, Account.Name FROM Contact WHERE LastName = 'q'];
        row('queried with the parent', 66, 'update', q);
        q.Account.Name = 'changed';
        row('its parent changed', 66, 'update', q);
        Account other = new Account(Name = 'other');
        insert other;
        q.AccountId = other.Id;
        row('another AccountId assigned', 66, 'update', q);
        q.Account = other;
        row('another parent assigned', 66, 'update', q);
        q = [SELECT Id, LastName, Account.Name FROM Contact WHERE LastName = 'q'];
        q.Account = up;
        row('queried without AccountId, another parent assigned', 66, 'update', q);
        Contact copy = q.clone(false, false);
        row('clone of a queried contact', 66, 'insert', copy);
        done();
    }
    @IsTest
    static void statementsOf67() {
        for (String how : new List<String>{ 'insert', 'insert as user', 'insert as system', 'insert list', 'Database.insert(list, false)', 'Database.insert(list, true)', 'Database.insert user mode', 'Database.insert system mode', 'upsert', 'Database.upsert(list, false)' }) {
            row(how + ', new record', 67, how, made('queried parent'));
        }
        for (String how : new List<String>{ 'upsert', 'Database.upsert(list, false)', 'update', 'Database.update(list, false)' }) {
            row(how + ', old record', 67, how, old('queried parent'));
        }
        for (String how : new List<String>{ 'upsert', 'Database.upsert(list, false)', 'update', 'Database.update(list, false)' }) {
            row(how + ', old record with AccountId', 67, how, old('queried parent and AccountId'));
        }
        done();
    }
    @IsTest
    static void queriedContactSavedBy67() {
        made('whole parent');
        insert new Contact(LastName = 'q', AccountId = up.Id);
        Contact q = [SELECT Id, LastName, AccountId, Account.Name FROM Contact WHERE LastName = 'q'];
        row('queried with the parent', 67, 'update', q);
        q.Account.Name = 'changed';
        row('its parent changed', 67, 'update', q);
        Account other = new Account(Name = 'other');
        insert other;
        q.AccountId = other.Id;
        row('another AccountId assigned', 67, 'update', q);
        q.Account = other;
        row('another parent assigned', 67, 'update', q);
        q = [SELECT Id, LastName, Account.Name FROM Contact WHERE LastName = 'q'];
        q.Account = up;
        row('queried without AccountId, another parent assigned', 67, 'update', q);
        Contact copy = q.clone(false, false);
        row('clone of a queried contact', 67, 'insert', copy);
        done();
    }
}
