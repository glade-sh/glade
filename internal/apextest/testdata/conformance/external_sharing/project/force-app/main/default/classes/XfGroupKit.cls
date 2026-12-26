@IsTest public class XfGroupKit {
    static Integer users = 0;
    static User make(String profile, Id roleId, Id contactId) {
        users++;
        User u = new User(ProfileId = profile == 'Guest' ? [SELECT Id FROM Profile WHERE UserType = 'Guest' ORDER BY Name LIMIT 1].Id : [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id, UserRoleId = roleId, ContactId = contactId, LastName = 'Xf', Alias = 'xf' + users, Email = 'xf@example.invalid', Username = 'xf' + users + 'y' + Math.abs(Crypto.getRandomInteger()) + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        insert u;
        return u;
    }
    static String said(Boolean ok, List<Database.Error> errors) { return ok ? 'ok' : String.valueOf(errors[0].getStatusCode()); }
    // Records of a queue and records shared with a public group; the user is a
    // member of Yes and not of No.
    public static void check(String profile) {
        List<String> notes = new List<String>();
        UserRole r = new UserRole(Name = 'XfRole'); insert r;
        User owner = make('System Administrator', r.Id, null), u;
        Contact person;
        System.runAs(owner) { Account home = new Account(Name = 'xf home'); insert home; person = new Contact(LastName = 'xf person', AccountId = home.Id); insert person; }
        Map<String, Group> groups = new Map<String, Group>();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            u = make(profile, null, profile == 'Guest' ? null : person.Id);
            insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :(profile == 'Guest' ? 'XfRead' : 'XfFull')].Id);
            for (String way : new List<String>{ 'queueYes', 'queueNo', 'groupYes', 'groupNo' }) {
                Group g = new Group(Name = 'Xf' + way, DeveloperName = 'Xf' + way, Type = way.startsWith('queue') ? 'Queue' : 'Regular');
                insert g; groups.put(way, g);
                if (way.startsWith('queue')) insert new QueueSobject(QueueId = g.Id, SobjectType = 'XfWU__c');
                if (way.endsWith('Yes')) { Database.SaveResult s = Database.insert(new GroupMember(GroupId = g.Id, UserOrGroupId = u.Id), false); if (!s.isSuccess()) notes.add(way + ':' + said(false, s.getErrors())); }
            }
        }
        Map<String, SObject> rows = new Map<String, SObject>();
        System.runAs(owner) {
            for (String way : groups.keySet()) {
                XfWU__c o = new XfWU__c(Name = 'xf ' + way);
                if (way.startsWith('queue')) o.OwnerId = groups.get(way).Id;
                insert o; rows.put(way, o);
                if (!way.startsWith('queue')) {
                    SObject s = Schema.getGlobalDescribe().get('XfWU__Share').newSObject();
                    s.put('ParentId', o.Id); s.put('UserOrGroupId', groups.get(way).Id); s.put('AccessLevel', 'Read');
                    Database.SaveResult d = Database.insert(s, false); if (!d.isSuccess()) notes.add(way + 'Share:' + said(false, d.getErrors()));
                }
            }
        }
        List<Id> ids = new List<Id>(); for (SObject o : rows.values()) ids.add(o.Id);
        List<String> out = new List<String>();
        System.runAs(u) {
            Set<Id> seen = new Map<Id, SObject>(XfWith.run('SELECT Id FROM XfWU__c WHERE Id IN :ids', ids)).keySet();
            Map<Id, String> level = new Map<Id, String>();
            for (UserRecordAccess a : [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :u.Id AND RecordId IN :ids]) level.put(a.RecordId, a.MaxAccessLevel);
            for (String way : rows.keySet()) {
                Id i = rows.get(way).Id;
                Database.SaveResult d = XfWith.edit(new XfWU__c(Id = i, Name = 'xf new'));
                out.add(way + '=' + (seen.contains(i) ? 'ws' : '-') + '/' + level.get(i) + '/' + said(d.isSuccess(), d.getErrors()));
            }
        }
        System.assert(false, 'XF ' + String.join(out, ' ') + ' notes ' + String.join(notes, ','));
    }
    // The guest user that belongs to the site, with a record that a guest rule names.
    public static void site() {
        User u = [SELECT Id FROM User WHERE UserType = 'Guest' AND Profile.Name = 'Synthetic Site Profile' LIMIT 1];
        XfWU__c rule = new XfWU__c(Name = 'rule'), other = new XfWU__c(Name = 'other');
        System.runAs(new User(Id = UserInfo.getUserId())) { u.IsActive = true; update u; insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XfRead'].Id); }
        insert new List<SObject>{ rule, other };
        List<Id> ids = new List<Id>{ rule.Id, other.Id };
        String seen;
        System.runAs(u) {
            Map<Id, SObject> got = new Map<Id, SObject>(XfWith.run('SELECT Id FROM XfWU__c WHERE Id IN :ids', ids));
            seen = 'rule=' + got.containsKey(rule.Id) + ' other=' + got.containsKey(other.Id) + ' without=' + XfWithout.run('SELECT Id FROM XfWU__c WHERE Id IN :ids', ids).size();
        }
        System.assert(false, 'XF ' + seen);
    }
    static List<String> refused = new List<String>();
    static Id save(String way, SObject o) {
        Database.SaveResult r = Database.insert(o, false);
        if (r.isSuccess()) return o.Id;
        refused.add(way + ':' + said(false, r.getErrors()));
        return null;
    }
    // Contacts, Cases and Opportunities of an Account that the user owns
    // (own) or that is shared with him together with its children (shr), and a
    // Contact that is shared itself (one).
    public static void children(String profile) {
        UserRole r = new UserRole(Name = 'XfRole'); insert r;
        User owner = make('System Administrator', r.Id, null), u;
        Contact person;
        System.runAs(owner) { Account home = new Account(Name = 'xf home'); insert home; person = new Contact(LastName = 'xf person', AccountId = home.Id); insert person; }
        System.runAs(new User(Id = UserInfo.getUserId())) {
            u = make(profile, null, person.Id);
            insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XfOpp'].Id);
            insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XfCase'].Id);
        }
        Map<String, Id> rows = new Map<String, Id>();
        System.runAs(owner) {
            Account own = new Account(Name = 'xf own', OwnerId = u.Id), shr = new Account(Name = 'xf shr'), one = new Account(Name = 'xf one');
            insert new List<Account>{ own, shr, one };
            if (save('shr', new AccountShare(AccountId = shr.Id, UserOrGroupId = u.Id, AccountAccessLevel = 'Read', OpportunityAccessLevel = 'Read', CaseAccessLevel = 'Read')) == null)
                save('shr2', new AccountShare(AccountId = shr.Id, UserOrGroupId = u.Id, AccountAccessLevel = 'Read', OpportunityAccessLevel = 'Read'));
            for (Account a : new List<Account>{ own, shr, one }) {
                String way = a.Name.substring(3);
                rows.put(way + 'Contact', save(way + 'Contact', new Contact(LastName = 'xf ' + way, AccountId = a.Id, OwnerId = owner.Id)));
                rows.put(way + 'Case', save(way + 'Case', new Case(Subject = 'xf ' + way, AccountId = a.Id, OwnerId = owner.Id)));
                rows.put(way + 'Opportunity', save(way + 'Opportunity', new Opportunity(Name = 'xf ' + way, AccountId = a.Id, OwnerId = owner.Id, StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1))));
            }
            Schema.SObjectType t = Schema.getGlobalDescribe().get('ContactShare');
            if (t == null) refused.add('one:noShareObject'); else { try { SObject s = t.newSObject(); s.put('ContactId', rows.get('oneContact')); s.put('UserOrGroupId', u.Id); s.put('ContactAccessLevel', 'Read'); save('one', s); } catch (SObjectException e) { refused.add('one:notEditable'); } }
        }
        List<String> out = new List<String>();
        System.runAs(u) {
            for (String way : rows.keySet()) {
                Id i = rows.get(way); if (i == null) continue;
                List<Id> ids = new List<Id>{ i };
                String name = String.valueOf(i.getSobjectType());
                UserRecordAccess a = [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :u.Id AND RecordId = :i];
                SObject o = i.getSobjectType().newSObject(i); o.put(name == 'Contact' ? 'LastName' : name == 'Case' ? 'Subject' : 'Name', 'xf new');
                Database.SaveResult d = XfWith.edit(o);
                out.add(way + '=' + XfWith.run('SELECT Id FROM ' + name + ' WHERE Id IN :ids', ids).size() + '/' + a.MaxAccessLevel + '/' + said(d.isSuccess(), d.getErrors()));
            }
        }
        System.assert(false, 'XF ' + String.join(out, ' ') + ' notes ' + String.join(refused, ','));
    }
}
