@IsTest public class XeKit {
    static Integer users = 0;
    static User owner; static Account home; static Contact person;
    static User make(String profile, Id roleId, Id contactId) {
        users++;
        User u = new User(ProfileId = profile == 'Guest' ? [SELECT Id FROM Profile WHERE UserType = 'Guest' ORDER BY Name LIMIT 1].Id : [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id, UserRoleId = roleId, ContactId = contactId, LastName = 'Xe', Alias = 'xe' + users, Email = 'xe@example.invalid', Username = 'xe' + users + 'x' + Math.abs(Crypto.getRandomInteger()) + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        insert u;
        return u;
    }
    static User actor(String profile) {
        UserRole r = new UserRole(Name = 'XeRole'); insert r;
        owner = make('System Administrator', r.Id, null);
        Boolean portal = profile.contains('Community');
        System.runAs(owner) {
            home = new Account(Name = 'home'); insert home;
            person = new Contact(LastName = 'Xe', AccountId = home.Id); insert person;
        }
        User u;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            u = make(profile, null, portal ? person.Id : null);
            insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :(profile == 'Guest' ? 'XeRead' : 'XeFull')].Id);
        }
        return u;
    }
    static SObject row(String name, String way) { SObject o = Schema.getGlobalDescribe().get(name).newSObject(); o.put('Name', way); return o; }
    static Set<String> skipped = new Set<String>();
    static void add(Map<String, SObject> out, String way, SObject o) {
        try { insert o; out.put(way, o); } catch (DmlException e) { skipped.add(way + ':' + e.getDmlType(0)); }
    }
    static void share(Map<String, SObject> out, String way, SObject s) {
        try { insert s; } catch (DmlException e) { out.remove(way); skipped.add(way + ':' + e.getDmlType(0)); }
    }
    static Map<String, SObject> masters(String name, Id who) {
        Map<String, SObject> out = new Map<String, SObject>();
        for (String way : new List<String>{'own', 'none', 'read', 'edit'}) {
            if (name == 'Account' || name == 'Contact') {
                Account a = new Account(Name = way);
                if (way == 'own') { if (person == null) continue; a = home; } else insert a;
                SObject o = a;
                if (way == 'read' || way == 'edit') { out.put(way, a); share(out, way, new AccountShare(AccountId = a.Id, UserOrGroupId = who, AccountAccessLevel = way == 'read' ? 'Read' : 'Edit', OpportunityAccessLevel = 'None')); if (!out.containsKey(way)) continue; }
                if (name == 'Contact') { if (way == 'own') o = person; else { o = new Contact(LastName = way, AccountId = a.Id); insert o; } }
                out.put(way, o);
                continue;
            }
            SObject o = row(name, way);
            if (way == 'own') o.put('OwnerId', who);
            add(out, way, o);
            if (out.containsKey(way) && (way == 'read' || way == 'edit')) {
                Schema.SObjectType shares = Schema.getGlobalDescribe().get(name.replace('__c', '__Share'));
                if (shares == null) { out.remove(way); skipped.add(way + ':noShareObject'); continue; }
                SObject s = shares.newSObject();
                s.put('ParentId', o.Id); s.put('UserOrGroupId', who); s.put('AccessLevel', way == 'read' ? 'Read' : 'Edit');
                share(out, way, s);
            }
        }
        return out;
    }
    static Map<String, SObject> tree(String name, Id who) {
        if (name == 'Account' || name == 'Contact') return masters(name, who);
        Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get(name).getDescribe().fields.getMap();
        if (!fields.containsKey('m1__c')) return masters(name, who);
        Map<String, SObject> first = tree(String.valueOf(fields.get('m1__c').getDescribe().getReferenceTo()[0]), who), out = new Map<String, SObject>();
        if (!fields.containsKey('m2__c')) {
            for (String way : first.keySet()) { SObject o = row(name, way); o.put('M1__c', first.get(way).Id); add(out, way, o); }
            return out;
        }
        Map<String, SObject> second = tree(String.valueOf(fields.get('m2__c').getDescribe().getReferenceTo()[0]), who);
        for (String way : first.keySet()) for (String other : second.keySet()) { SObject o = row(name, way + '+' + other); o.put('M1__c', first.get(way).Id); o.put('M2__c', second.get(other).Id); add(out, way + '+' + other, o); }
        return out;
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
    static Map<Id, String> seen(Boolean sharing, String name, String mode, List<Id> ids) {
        Map<Id, String> out = new Map<Id, String>();
        String soql = 'SELECT Id, UserRecordAccess.HasReadAccess, UserRecordAccess.HasEditAccess, UserRecordAccess.HasDeleteAccess, UserRecordAccess.HasTransferAccess, UserRecordAccess.HasAllAccess, UserRecordAccess.MaxAccessLevel FROM ' + name + ' WHERE Id IN :ids' + mode;
        try {
            for (SObject o : sharing ? XeWith.run(soql, ids) : XeWithout.run(soql, ids)) out.put(o.Id, flags((UserRecordAccess) o.getSObject('UserRecordAccess')));
        } catch (Exception e) { for (Id i : ids) out.put(i, e.getTypeName()); }
        return out;
    }
    // way=<asked by the administrator>, then where it differs: self, and the
    // row of a query with sharing (ws), in user mode (um), without sharing (wo)
    // and with sharing in system mode (sm); null means that the query does not
    // return the record.
    static String look(String profile, String name) {
        User u = actor(profile);
        Map<String, SObject> made;
        System.runAs(owner) { made = tree(name, u.Id); }
        // The user creates a detail of the master that nobody shares with the user.
        if (name.startsWith('Xe') && made.containsKey('none') && Schema.getGlobalDescribe().get(name).getDescribe().fields.getMap().containsKey('m1__c')) {
            SObject o = row(name, 'made'); o.put('M1__c', made.get('none').get('M1__c'));
            System.runAs(u) { try { XeWithout.save(o); made.put('made', o); } catch (DmlException e) { skipped.add('made:' + e.getDmlType(0)); } catch (TypeException e) { skipped.add('made:TypeException'); } }
        }
        List<Id> ids = new List<Id>(); for (SObject o : made.values()) ids.add(o.Id);
        Map<Id, String> asked = direct(ids, u.Id);
        Map<String, Map<Id, String>> views = new Map<String, Map<Id, String>>();
        System.runAs(u) {
            views.put('self', direct(ids, u.Id));
            views.put('ws', seen(true, name, '', ids));
            views.put('um', seen(false, name, ' WITH USER_MODE', ids));
            views.put('wo', seen(false, name, '', ids));
            views.put('sm', seen(true, name, ' WITH SYSTEM_MODE', ids));
        }
        List<String> out = new List<String>();
        for (String way : made.keySet()) {
            Id i = made.get(way).Id; String a = asked.get(i), line = way + '=' + a;
            for (String view : new List<String>{'self', 'ws', 'um', 'wo', 'sm'}) { String b = views.get(view).get(i); if (b != a) line += ' ' + view + ':' + b; }
            out.add(line);
        }
        List<String> no = new List<String>(skipped); no.sort();
        return 'XE|' + String.join(out, ' ') + (no.isEmpty() ? '' : ' skipped ' + String.join(no, ','));
    }
    public static void check(String profile, String name) { System.assert(false, look(profile, name)); }
}
