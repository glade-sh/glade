@IsTest public class XfKit {
    static Integer users = 0;
    static User owner; static Account home, away; static Contact person, matePerson, farPerson; static User mate;
    static Map<String, SObject> rows = new Map<String, SObject>();
    static Set<String> notes = new Set<String>();
    static User make(String profile, Id roleId, Id contactId) {
        users++;
        User u = new User(ProfileId = profile == 'Guest' ? [SELECT Id FROM Profile WHERE UserType = 'Guest' ORDER BY Name LIMIT 1].Id : [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id, UserRoleId = roleId, ContactId = contactId, LastName = 'Xf', Alias = 'xf' + users, Email = 'xf@example.invalid', Username = 'xf' + users + 'x' + Math.abs(Crypto.getRandomInteger()) + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        insert u;
        return u;
    }
    static void grant(Id who, List<String> names) {
        for (String name : names) {
            Database.SaveResult r = Database.insert(new PermissionSetAssignment(AssigneeId = who, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :name].Id), false);
            if (r.isSuccess()) { notes.add('has:' + name); return; }
        }
        notes.add('no:' + names[names.size() - 1]);
    }
    static User actor(String profile, String name) {
        UserRole r = new UserRole(Name = 'XfRole'); insert r;
        owner = make('System Administrator', r.Id, null);
        System.runAs(new User(Id = UserInfo.getUserId())) { insert new PermissionSetAssignment(AssigneeId = owner.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XfAdmin'].Id); }
        System.runAs(owner) {
            home = new Account(Name = 'xf home'); away = new Account(Name = 'xf away'); insert new List<Account>{ home, away };
            person = new Contact(LastName = 'xf person', AccountId = home.Id); matePerson = new Contact(LastName = 'xf mate', AccountId = home.Id); farPerson = new Contact(LastName = 'xf far', AccountId = away.Id);
            insert new List<Contact>{ person, matePerson, farPerson };
        }
        User u;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            u = make(profile, null, profile == 'Guest' ? null : person.Id);
            if (profile != 'Guest') mate = make(profile, null, matePerson.Id);
            if (name.endsWith('__c')) { grant(u.Id, new List<String>{ profile == 'Guest' ? 'XfRead' : 'XfFull' }); }
            if (name == 'Case') grant(u.Id, new List<String>{ 'XfCase', 'XfSee' });
            else if (name == 'Opportunity') grant(u.Id, new List<String>{ 'XfOpp' });
            else grant(u.Id, new List<String>{ 'XfStd', 'XfSee' });
        }
        return u;
    }
    static void put(String way, SObject o) {
        Database.SaveResult r = Database.insert(o, false);
        if (r.isSuccess()) rows.put(way, o); else notes.add(way + ':' + r.getErrors()[0].getStatusCode());
    }
    static void share(String way, String table, String parent, String level, Id who, Map<String, String> more) {
        if (!rows.containsKey(way)) return;
        Schema.SObjectType t = Schema.getGlobalDescribe().get(table);
        if (t == null) { rows.remove(way); notes.add(way + ':noShareObject'); return; }
        SObject s = t.newSObject();
        s.put(parent, rows.get(way).Id); s.put('UserOrGroupId', who); s.put(level, way == 'read' ? 'Read' : 'Edit');
        for (String f : more.keySet()) s.put(f, more.get(f));
        Database.SaveResult r = Database.insert(s, false);
        if (!r.isSuccess()) { rows.remove(way); notes.add(way + ':' + r.getErrors()[0].getStatusCode()); }
    }
    static SObject row(String name, String way, Map<String, Object> more) {
        SObject o = Schema.getGlobalDescribe().get(name).newSObject();
        o.put(name == 'Contact' ? 'LastName' : name == 'Case' ? 'Subject' : 'Name', 'xf ' + way);
        if (name == 'Opportunity') { o.put('StageName', 'Prospecting'); o.put('CloseDate', Date.newInstance(2030, 1, 1)); }
        for (String f : more.keySet()) o.put(f, more.get(f));
        return o;
    }
    static void build(String name, User u) {
        Map<String, Object> none = new Map<String, Object>();
        Map<String, String> plain = new Map<String, String>();
        Boolean guest = mate == null;
        put('none', row(name, 'none', name == 'Contact' || name == 'Case' ? new Map<String, Object>{ 'AccountId' => away.Id } : none));
        put('owned', row(name, 'owned', new Map<String, Object>{ 'OwnerId' => u.Id }));
        if (!guest) put('mate', row(name, 'mate', new Map<String, Object>{ 'OwnerId' => mate.Id }));
        if (name.endsWith('__c')) {
            put('read', row(name, 'read', none)); share('read', name.replace('__c', '__Share'), 'ParentId', 'AccessLevel', u.Id, plain);
            put('edit', row(name, 'edit', none)); share('edit', name.replace('__c', '__Share'), 'ParentId', 'AccessLevel', u.Id, plain);
            if (name == 'XfWU__c') { put('acct', row(name, 'acct', new Map<String, Object>{ 'A__c' => home.Id })); put('rule', row(name, 'x', new Map<String, Object>{ 'Name' => 'rule' })); }
        } else if (name == 'Account') {
            rows.put('home', home);
            put('child', row(name, 'child', new Map<String, Object>{ 'ParentId' => home.Id }));
            Map<String, String> opp = new Map<String, String>{ 'OpportunityAccessLevel' => 'None' };
            put('read', row(name, 'read', none)); share('read', 'AccountShare', 'AccountId', 'AccountAccessLevel', u.Id, opp);
            put('edit', row(name, 'edit', none)); share('edit', 'AccountShare', 'AccountId', 'AccountAccessLevel', u.Id, opp);
        } else if (name == 'Contact') {
            rows.put('self', person); rows.put('acct', matePerson);
            put('loose', row(name, 'loose', none));
            for (String way : new List<String>{ 'read', 'edit' }) {
                Account a = new Account(Name = 'xf ' + way); insert a; rows.put(way, a);
                share(way, 'AccountShare', 'AccountId', 'AccountAccessLevel', u.Id, new Map<String, String>{ 'OpportunityAccessLevel' => 'None' });
                if (rows.containsKey(way)) { rows.remove(way); put(way, row(name, way, new Map<String, Object>{ 'AccountId' => a.Id })); }
            }
        } else {
            put('acct', row(name, 'acct', new Map<String, Object>{ 'AccountId' => home.Id }));
            if (name == 'Case') {
                put('self', row(name, 'self', new Map<String, Object>{ 'ContactId' => person.Id }));
                put('coll', row(name, 'coll', new Map<String, Object>{ 'ContactId' => matePerson.Id }));
            }
            put('read', row(name, 'read', none)); share('read', name + 'Share', name + 'Id', name + 'AccessLevel', u.Id, plain);
            put('edit', row(name, 'edit', none)); share('edit', name + 'Share', name + 'Id', name + 'AccessLevel', u.Id, plain);
        }
    }
    static Map<String, String> codes = new Map<String, String>();
    static String said(Boolean ok, List<Database.Error> errors) {
        if (ok) return 'ok';
        String code = String.valueOf(errors[0].getStatusCode());
        codes.put(code, errors[0].getMessage().replaceAll('[a-zA-Z0-9]{18}', '<id>'));
        return code;
    }
    static String flags(UserRecordAccess a) {
        if (a == null) return 'norow';
        return (a.HasReadAccess ? 'R' : '-') + (a.HasEditAccess ? 'E' : '-') + (a.HasDeleteAccess ? 'D' : '-') + (a.HasTransferAccess ? 'T' : '-') + (a.HasAllAccess ? 'A' : '-') + '/' + a.MaxAccessLevel;
    }
    static Map<Id, String> direct(List<Id> ids, Id who) {
        Map<Id, String> out = new Map<Id, String>();
        try {
            for (UserRecordAccess a : [SELECT RecordId, HasReadAccess, HasEditAccess, HasDeleteAccess, HasTransferAccess, HasAllAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :who AND RecordId IN :ids]) out.put(a.RecordId, flags(a));
        } catch (Exception e) { for (Id i : ids) out.put(i, e.getTypeName()); }
        return out;
    }
    static Map<Id, String> seen(String view, String name, List<Id> ids) {
        Map<Id, String> out = new Map<Id, String>();
        String soql = 'SELECT Id FROM ' + name + ' WHERE Id IN :ids';
        try {
            List<SObject> got;
            if (view == 'ws') got = XfWith.run(soql, ids);
            else if (view == 'wo') got = XfWithout.run(soql, ids);
            else if (view == 'um') got = XfWithout.run(soql + ' WITH USER_MODE', ids);
            else if (view == 'sm') got = XfWith.run(soql + ' WITH SYSTEM_MODE', ids);
            else {
                Test.setFixedSearchResults(ids);
                String sosl = 'FIND \'xf\' IN ALL FIELDS RETURNING ' + name + '(Id)';
                got = view == 'fs' ? XfWith.find(sosl)[0] : XfWithout.find(sosl)[0];
            }
            for (SObject o : got) out.put(o.Id, 'y');
        } catch (Exception e) { for (Id i : ids) out.put(i, e.getTypeName()); }
        return out;
    }
    // way=<views that return the record>|<UserRecordAccess read by the
    // administrator>|<by the user>|update with, without sharing, in user
    // mode|delete with, without sharing
    static String look(String profile, String name) {
        User u = actor(profile, name);
        System.runAs(owner) { build(name, u); }
        // The user's own insert, and a row he created that another user owns.
        System.runAs(u) {
            for (String way : new List<String>{ 'mine', 'gave' }) {
                try {
                    SObject o = row(name, way, new Map<String, Object>());
                    Database.SaveResult r = way == 'mine' ? XfWith.add(o) : XfWithout.add(o);
                    if (r.isSuccess()) rows.put(way, o); else notes.add(way + ':' + said(false, r.getErrors()));
                } catch (Exception e) { notes.add(way + ':' + e.getTypeName()); }
            }
        }
        System.runAs(owner) {
            if (rows.containsKey('mine')) { Id o = (Id) Database.query('SELECT OwnerId FROM ' + name + ' WHERE Id = \'' + rows.get('mine').Id + '\'')[0].get('OwnerId'); notes.add('mineOwner:' + (o == u.Id ? 'user' : 'other')); }
            if (rows.containsKey('gave')) {
                Database.SaveResult r = Database.update(row(name, 'gave', new Map<String, Object>{ 'Id' => rows.get('gave').Id, 'OwnerId' => owner.Id }), false);
                if (!r.isSuccess()) { rows.remove('gave'); notes.add('gave:' + said(false, r.getErrors())); }
            }
        }
        List<Id> ids = new List<Id>(); for (SObject o : rows.values()) ids.add(o.Id);
        Map<Id, String> asked = direct(ids, u.Id), self;
        List<String> views = new List<String>{ 'ws', 'wo', 'um', 'sm', 'fs', 'fo' };
        Map<String, Map<Id, String>> got = new Map<String, Map<Id, String>>();
        Map<String, String> dml = new Map<String, String>();
        String counted;
        System.runAs(u) {
            self = direct(ids, u.Id);
            for (String view : views) got.put(view, seen(view, name, ids));
            try { counted = XfWith.count('SELECT COUNT() FROM ' + name + ' WHERE Id IN :ids', ids) + '/' + XfWithout.count('SELECT COUNT() FROM ' + name + ' WHERE Id IN :ids', ids); } catch (Exception e) { counted = e.getTypeName(); }
            for (String way : rows.keySet()) {
                SObject o = row(name, way, new Map<String, Object>{ 'Id' => rows.get(way).Id });
                if (way == 'rule') continue;
                List<String> told = new List<String>();
                Database.SaveResult r;
                try { r = XfWith.edit(o); told.add(said(r.isSuccess(), r.getErrors())); } catch (Exception e) { told.add(e.getTypeName()); }
                try { r = XfWithout.edit(o); told.add(said(r.isSuccess(), r.getErrors())); } catch (Exception e) { told.add(e.getTypeName()); }
                try { r = XfWithout.editAsUser(o); told.add(r == null ? 'na' : said(r.isSuccess(), r.getErrors())); } catch (Exception e) { told.add(e.getTypeName()); }
                if (name.endsWith('__c')) {
                    Savepoint p = Database.setSavepoint();
                    Database.DeleteResult d;
                    try { d = XfWith.remove(o.Id); told.add(said(d.isSuccess(), d.getErrors())); } catch (Exception e) { told.add(e.getTypeName()); }
                    Database.rollback(p);
                }
                dml.put(way, String.join(told, ','));
            }
        }
        List<String> out = new List<String>();
        for (String way : rows.keySet()) {
            Id i = rows.get(way).Id; String line = '';
            for (String view : views) { String s = got.get(view).get(i); if (s != null) line += (line == '' ? '' : '+') + view + (s == 'y' ? '' : '!' + s); }
            out.add(way + '=' + (line == '' ? '-' : line) + '|' + asked.get(i) + '|' + self.get(i) + '|' + dml.get(way));
        }
        out.add('count=' + counted);
        List<String> more = new List<String>(notes); more.sort(); out.add('notes ' + String.join(more, ','));
        for (String c : codes.keySet()) out.add('{' + c + ': ' + codes.get(c) + '}');
        return 'XF ' + String.join(out, ' ');
    }
    public static void check(String profile, String name) { System.assert(false, look(profile, name)); }

    static String text(SObject o, String path) {
        try {
            for (String p : path.split('\\.')) { if (p == 'Name') return String.valueOf(o.get('Name')); o = o.getSObject(p); if (o == null) return 'null'; }
            return 'end';
        } catch (Exception e) { return e.getTypeName(); }
    }
    static Integer many(SObject o, String rel) { List<SObject> l = o.getSObjects(rel); return l == null ? 0 : l.size(); }
    // A visible row with lookups to hidden masters and a visible parent with
    // hidden children.
    public static void kin(String profile) {
        User u = actor(profile, 'XfKid__c');
        SObject hidden, open, kid;
        System.runAs(owner) {
            hidden = row('XfWU__c', 'hidden', new Map<String, Object>{ 'A__c' => away.Id }); open = row('XfWW__c', 'open', new Map<String, Object>());
            insert hidden; insert open;
            kid = row('XfKid__c', 'kid', new Map<String, Object>{ 'A__c' => away.Id, 'H__c' => hidden.Id, 'V__c' => open.Id });
            insert kid;
        }
        List<String> out = new List<String>();
        System.runAs(u) {
            for (String view : new List<String>{ 'ws', 'wo', 'um' }) {
                String mode = view == 'um' ? ' WITH USER_MODE' : '';
                String soql = 'SELECT Id, A__c, H__c, A__r.Name, H__r.Name, H__r.A__r.Name FROM XfKid__c WHERE Id IN :ids' + mode;
                List<Id> ids = new List<Id>{ kid.Id };
                try {
                    List<SObject> l = view == 'ws' ? XfWith.run(soql, ids) : XfWithout.run(soql, ids);
                    out.add(view + ':' + l.size() + (l.isEmpty() ? '' : ' A=' + text(l[0], 'A__r.Name') + ' H=' + text(l[0], 'H__r.Name') + ' HA=' + text(l[0], 'H__r.A__r.Name') + ' ids=' + (l[0].get('A__c') != null) + '/' + (l[0].get('H__c') != null)));
                } catch (Exception e) { out.add(view + ':' + e.getTypeName()); }
                soql = 'SELECT Id FROM XfKid__c WHERE Id IN :ids AND H__r.Name = \'xf hidden\' AND A__r.Name = \'xf away\'' + mode;
                try { out.add('where:' + (view == 'ws' ? XfWith.run(soql, ids) : XfWithout.run(soql, ids)).size()); } catch (Exception e) { out.add('where:' + e.getTypeName()); }
                if (profile != 'Guest') {
                    ids = new List<Id>{ home.Id };
                    soql = 'SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id IN :ids' + mode;
                    try { List<SObject> l = view == 'ws' ? XfWith.run(soql, ids) : XfWithout.run(soql, ids); out.add('contacts:' + (l.isEmpty() ? 'noparent' : '' + many(l[0], 'Contacts'))); } catch (Exception e) { out.add('contacts:' + e.getTypeName()); }
                }
            }
        }
        List<String> more = new List<String>(notes); more.sort(); out.add('notes ' + String.join(more, ','));
        System.assert(false, 'XF ' + String.join(out, ' '));
    }
    public static void models() {
        List<String> out = new List<String>();
        for (EntityDefinition d : [SELECT QualifiedApiName, InternalSharingModel, ExternalSharingModel FROM EntityDefinition WHERE QualifiedApiName IN ('Account', 'Contact', 'Case', 'Opportunity', 'Lead', 'XfWU__c', 'XfWP__c', 'XfWR__c', 'XfWW__c', 'XfRU__c', 'XfRP__c', 'XfRR__c', 'XfPU__c', 'XfPP__c', 'XfNN__c') ORDER BY QualifiedApiName]) out.add(d.QualifiedApiName + '=' + d.InternalSharingModel + '/' + d.ExternalSharingModel);
        System.assert(false, 'XF ' + String.join(out, ' '));
    }
}
