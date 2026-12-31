@IsTest private with sharing class PaProbe__V__ {
    // k1 has a hidden parent, k2 a visible one.
    static User reader;
    static void seed() {
        User admin = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
        System.runAs(admin) {
            Database.insert(new PermissionSetAssignment(AssigneeId = admin.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'PaUse'].Id), false);
            reader = new User(ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id, Alias = 'pauser', LastName = 'Pa', Email = 'pa@example.com', Username = 'pa' + Crypto.getRandomLong() + '@example.com.pa', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
            insert reader;
            insert new PermissionSetAssignment(AssigneeId = reader.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'PaUse'].Id);
        }
        PaV__c a = new PaV__c(Name = 'hidden', Secret__c = 'classified', Num__c = 7);
        PaV__c b = new PaV__c(Name = 'mine', Secret__c = 'plain', Num__c = 1, OwnerId = reader.Id);
        insert new List<PaV__c>{ a, b };
        insert new List<PaK__c>{ new PaK__c(Name = 'k1', V__c = a.Id), new PaK__c(Name = 'k2', V__c = b.Id) };
    }
    static String get(SObject row, String path) {
        try {
            List<String> parts = path.split('\\.');
            for (Integer i = 0; i < parts.size() - 1; i++) { row = row.getSObject(parts[i]); if (row == null) return 'noparent'; }
            return String.valueOf(row.get(parts[parts.size() - 1]));
        } catch (Exception e) { return e.getTypeName(); }
    }
    static String ask(String q, List<String> paths) {
        List<String> out = new List<String>();
        for (String mode : new List<String>{ 'default', 'USER_MODE' }) {
            String text = mode == 'default' ? q.replace(' #', '') : q.replace('#', 'WITH USER_MODE');
            try {
                for (SObject row : Database.query(text)) for (String p : paths) out.add(mode + ' ' + p + '=' + get(row, p));
            } catch (Exception e) { out.add(mode + ' ' + e.getTypeName() + ':' + e.getMessage().left(120)); }
        }
        return String.join(out, '; ');
    }
    static void done(List<String> out) { System.assert(false, 'PA ' + String.join(out, ' | ')); }
    @IsTest static void q1_fields() {
        seed(); List<String> out = new List<String>();
        System.runAs(reader) {
            out.add(ask('SELECT Name, V__r.Name, V__r.Secret__c, V__r.Num__c, V__r.Id FROM PaK__c # ORDER BY Name', new List<String>{ 'Name', 'V__r.Name', 'V__r.Secret__c', 'V__r.Num__c' }));
            out.add(ask('SELECT Name, V__r.Secret__c FROM PaK__c # ORDER BY Name', new List<String>{ 'Name', 'V__r.Secret__c' }));
        }
        done(out);
    }
    with sharing class Node {
        List<SObject> read(String q) { return Database.query(q); }
    }
    @IsTest static void q1b_selflookup() {
        seed(); List<String> out = new List<String>();
        update new PaV__c(Id = [SELECT Id FROM PaV__c WHERE Name = 'mine'].Id, Up__c = [SELECT Id FROM PaV__c WHERE Name = 'hidden'].Id);
        System.runAs(reader) {
            for (String fields : new List<String>{ 'Up__c, Up__r.Name', 'Up__c, Up__r.Name, Up__r.Secret__c', 'Up__c, Up__r.Secret__c' })
                for (String mode : new List<String>{ '', ' WITH SYSTEM_MODE', ' WITH USER_MODE' }) {
                    String q = 'SELECT Name, ' + fields + ' FROM PaV__c WHERE Name = \'mine\'' + mode;
                    try { SObject row = new Node().read(q)[0]; out.add(fields + mode + '=' + (row.get('Up__c') != null) + '/' + (row.getSObject('Up__r') == null) + '/' + get(row, 'Up__r.Name') + '/' + get(row, 'Up__r.Secret__c')); } catch (Exception e) { out.add(fields + mode + '=' + e.getTypeName() + ':' + e.getMessage().left(120)); }
                }
        }
        done(out);
    }
    @IsTest static void q2_filter() {
        seed(); List<String> out = new List<String>();
        System.runAs(reader) {
            out.add(ask('SELECT Name FROM PaK__c WHERE V__r.Secret__c = \'classified\' #', new List<String>{ 'Name' }));
            out.add(ask('SELECT Name FROM PaK__c WHERE V__r.Secret__c = null #', new List<String>{ 'Name' }));
            out.add(ask('SELECT Name FROM PaK__c # ORDER BY V__r.Num__c DESC NULLS LAST', new List<String>{ 'Name' }));
        }
        done(out);
    }
    @IsTest static void q3_totals() {
        seed(); List<String> out = new List<String>();
        System.runAs(reader) {
            out.add(ask('SELECT MAX(V__r.Num__c) m, COUNT(V__r.Num__c) c, COUNT(Id) n FROM PaK__c #', new List<String>{ 'm', 'c', 'n' }));
            out.add(ask('SELECT V__r.Name k, V__r.Secret__c s, COUNT(Id) n FROM PaK__c # GROUP BY V__r.Name, V__r.Secret__c', new List<String>{ 'k', 's', 'n' }));
            out.add(ask('SELECT Name, FORMAT(V__r.Num__c) f FROM PaK__c # ORDER BY Name', new List<String>{ 'Name', 'f' }));
        }
        System.runAs(reader) {
            out.add(ask('SELECT COUNT(V__r.Id) i, COUNT(V__c) k FROM PaK__c #', new List<String>{ 'i', 'k' }));
            Integer before = Limits.getQueryRows(); Database.query('SELECT SUM(V__r.Num__c) s FROM PaK__c');
            out.add('rows ' + (Limits.getQueryRows() - before));
        }
        done(out);
    }
    @IsTest static void q4_typeof() {
        seed(); List<String> out = new List<String>();
        Account a = new Account(Name = 'hidden account', Phone = '5550100'); insert a;
        insert new Task(Subject = 'call', WhatId = a.Id, OwnerId = reader.Id);
        System.runAs(reader) {
            out.add('accounts=' + [SELECT COUNT() FROM Account]);
            out.add(ask('SELECT Id, TYPEOF What WHEN Account THEN Phone END FROM Task #', new List<String>{ 'What.Phone' }));
            out.add(ask('SELECT Id, TYPEOF What WHEN Account THEN Name, Phone END FROM Task #', new List<String>{ 'What.Name', 'What.Phone' }));
            out.add(ask('SELECT Id, What.Type FROM Task #', new List<String>{ 'What.Type' }));
            out.add(ask('SELECT Id, What.Name, What.Id FROM Task #', new List<String>{ 'What.Name' }));
        }
        done(out);
    }
    @IsTest static void q5_search() {
        seed(); List<String> out = new List<String>(); List<Id> found = new List<Id>();
        for (PaK__c k : [SELECT Id FROM PaK__c]) found.add(k.Id);
        System.runAs(reader) {
            Test.setFixedSearchResults(found);
            for (SObject row : Search.query('FIND \'k*\' IN ALL FIELDS RETURNING PaK__c(Name, V__r.Name, V__r.Secret__c ORDER BY Name)')[0]) out.add(get(row, 'Name') + '=' + get(row, 'V__r.Name') + '/' + get(row, 'V__r.Secret__c'));
        }
        done(out);
    }
    static String access(List<SObject> rows) {
        List<String> out = new List<String>();
        for (SObject row : rows) out.add(get(row, 'Name') + '=' + get(row, 'UserRecordAccess.HasReadAccess') + '/' + get(row, 'UserRecordAccess.HasEditAccess') + '/' + get(row, 'UserRecordAccess.MaxAccessLevel'));
        return String.join(out, ',');
    }
    static List<SObject> drain(Database.QueryLocator l) {
        List<SObject> out = new List<SObject>(); Database.QueryLocatorIterator it = l.iterator();
        while (it.hasNext()) out.add(it.next());
        return out;
    }
    @IsTest static void q6_pages() {
        seed(); List<String> out = new List<String>();
        insert new PaV__Share(ParentId = [SELECT Id FROM PaV__c WHERE Name = 'hidden'].Id, UserOrGroupId = reader.Id, AccessLevel = 'Read');
        String q = 'SELECT Name, UserRecordAccess.HasReadAccess, UserRecordAccess.HasEditAccess, UserRecordAccess.MaxAccessLevel FROM PaV__c ORDER BY Name';
        Database.QueryLocator opened;
        System.runAs(reader) {
            out.add('query ' + access(Database.query(q)));
            try { out.add('locator ' + access(drain(Database.getQueryLocator(q)))); } catch (Exception e) { out.add('locator ' + e.getTypeName() + ':' + e.getMessage().left(120)); }
            try { out.add('cursor ' + access(Database.getCursor(q).fetch(0, 2))); } catch (Exception e) { out.add('cursor ' + e.getTypeName() + ':' + e.getMessage().left(120)); } //CURSOR
            opened = Database.getQueryLocator(q);
        }
        try { out.add('other user ' + access(drain(opened))); } catch (Exception e) { out.add('other user ' + e.getTypeName() + ':' + e.getMessage().left(120)); }
        done(out);
    }
}
