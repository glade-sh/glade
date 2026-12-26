public without sharing class JgKit {
    public class JgException extends Exception {}
    public static Map<String, User> us = new Map<String, User>();
    static final String TAG = String.valueOf(Crypto.getRandomLong());
    static Id role(String n) { return [SELECT Id FROM UserRole WHERE DeveloperName = :n].Id; }
    static Id grp(String n) { return [SELECT Id FROM Group WHERE DeveloperName = :n].Id; }
    static User make(String n, String profile, Id role, Id contact) {
        User x = new User(ProfileId = [SELECT Id FROM Profile WHERE Name = :profile].Id, Alias = n.left(8), LastName = n, Email = 'jg@example.com', Username = 'jg' + n + TAG + '@example.com.jg', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        if (role != null) x.UserRoleId = role;
        if (contact != null) x.ContactId = contact;
        us.put(n, x); return x;
    }
    static void member(String g, Id who) { insert new GroupMember(GroupId = grp(g), UserOrGroupId = who); }
    public static String err(Exception e) { return '!' + e.getTypeName() + ':' + e.getMessage().left(110); }
    public static void people(String portal) {
        User admin = [SELECT Id, UserRoleId FROM User WHERE Id = :UserInfo.getUserId()];
        System.runAs(admin) {
            if (admin.UserRoleId == null) { admin.UserRoleId = role('JgTop'); update admin; }
            List<User> l = new List<User>();
            for (String r : new List<String>{ 'Top', 'Mid', 'Low', 'Other', 'OtherTop', 'OtherSub' }) l.add(make('u' + r, 'Standard User', role('Jg' + r), null));
            for (String n : new List<String>{ 'plain', 'src', 'srcIn', 'tgt', 'tgtIn' }) l.add(make(n, 'Standard User', null, null));
            l.add(make('tgtLow', 'Standard User', role('JgOtherSub'), null)); l.add(make('noBoss', 'Standard User', role('JgOtherSub'), null));
            insert l;
        }
        if (portal != null) {
            Account a; Contact c;
            System.runAs(admin) { a = new Account(Name = 'home'); insert a; c = new Contact(LastName = 'c', AccountId = a.Id); insert c; insert make('portal', portal, null, c.Id); }
        }
        System.runAs(admin) {
            List<PermissionSetAssignment> p = new List<PermissionSetAssignment>(); Id ps = [SELECT Id FROM PermissionSet WHERE Name = 'JgUse'].Id;
            for (User x : us.values()) p.add(new PermissionSetAssignment(AssigneeId = x.Id, PermissionSetId = ps));
            insert p;
            member('JgSrc', us.get('src').Id); member('JgSrcIn', us.get('srcIn').Id); member('JgSrc', grp('JgSrcIn'));
            member('JgTgt', us.get('tgt').Id); member('JgTgtIn', us.get('tgtIn').Id); member('JgTgt', grp('JgTgtIn')); member('JgTgt', us.get('tgtLow').Id); member('JgPlain', us.get('noBoss').Id);
        }
    }
    static String level(UserRecordAccess a) { return a.HasReadAccess ? a.MaxAccessLevel.left(1) : '-'; }
    static String see(User who, List<SObject> all, String f) {
        Map<Id, String> n = new Map<Id, String>(); for (SObject o : all) n.put(o.Id, String.valueOf(o.get(f)));
        String t = String.valueOf(all[0].getSObjectType()); Set<Id> hit = new Set<Id>(); Map<Id, String> lv = new Map<Id, String>(); List<Id> ids = new List<Id>(n.keySet());
        System.runAs(who) { hit = JgSee.hits(t, ids); }
        Id uid = who.Id;
        for (UserRecordAccess a : [SELECT RecordId, HasReadAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId IN :ids WITH SYSTEM_MODE]) lv.put(a.RecordId, level(a));
        List<String> r = new List<String>(); for (Id i : ids) if (hit.contains(i) || lv.get(i) != '-') r.add(n.get(i) + (hit.contains(i) ? '+' : '.') + lv.get(i));
        r.sort(); return String.join(r, ' ');
    }
    // Four readers in one test. All records are asked for in one statement.
    public static void rules(List<String> readers, String portal) {
        people(portal); String s = ''; Map<Id, String> names = new Map<Id, String>(); Map<String, List<Id>> recs = new Map<String, List<Id>>();
        Id que = [SELECT Id FROM Group WHERE DeveloperName = 'JgQue' AND Type = 'Queue'].Id;
        for (String o : new List<String>{ 'JgGG__c', 'JgGE__c', 'JgRR__c', 'JgRE__c', 'JgRS__c', 'JgSR__c', 'JgSI__c', 'JgIG__c', 'JgGI__c', 'JgIC__c', 'JgIP__c', 'JgNO__c' }) {
            List<SObject> l = new List<SObject>();
            for (String n : new List<String>{ 'uTop', 'uMid', 'uLow', 'uOther', 'plain', 'src', 'srcIn', 'que' }) { SObject x = Schema.getGlobalDescribe().get(o).newSObject(); x.put('Name', n); x.put('OwnerId', n == 'que' ? que : us.get(n).Id); l.add(x); }
            Database.insert(l, AccessLevel.SYSTEM_MODE); recs.put(o, new List<Id>());
            for (SObject x : l) { recs.get(o).add(x.Id); names.put(x.Id, String.valueOf(x.get('Name'))); }
        }
        for (String reader : readers) {
            User who = us.get(reader); Id uid = who.Id; Set<Id> hit = new Set<Id>(); Map<Id, String> lv = new Map<Id, String>(); Set<Id> all = names.keySet();
            System.runAs(who) { for (String o : recs.keySet()) hit.addAll(JgSee.hits(o, recs.get(o))); }
            for (UserRecordAccess a : [SELECT RecordId, HasReadAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId IN :all WITH SYSTEM_MODE]) lv.put(a.RecordId, level(a));
            for (String o : new List<String>{ 'JgGG__c', 'JgGE__c', 'JgRR__c', 'JgRE__c', 'JgRS__c', 'JgSR__c', 'JgSI__c', 'JgIG__c', 'JgGI__c', 'JgIC__c', 'JgIP__c', 'JgNO__c' }) { List<String> r = new List<String>(); for (Id i : recs.get(o)) if (hit.contains(i) || lv.get(i) != '-') r.add(names.get(i) + (hit.contains(i) ? '+' : '.') + lv.get(i)); r.sort(); s += '\n' + reader + '.' + o.substring(2, 4) + '=' + String.join(r, ' '); }
        }
        throw new JgException('JGROWS' + s);
    }
    static SObject share(Id rec, Id who, String lvl) { return new JgNO__Share(ParentId = rec, UserOrGroupId = who, AccessLevel = lvl); }
    static Id roleGroup(String type, String r) { Id i = role(r); return [SELECT Id FROM Group WHERE Type = :type AND RelatedId = :i].Id; }
    // One record for each share. A name says who has the share.
    public static void shares(List<String> readers, String portal) {
        people(portal); String s = ''; List<JgNO__c> l = new List<JgNO__c>(); Map<String, Id> to = new Map<String, Id>();
        to.put('group', grp('JgTgt')); to.put('inner', grp('JgTgtIn')); to.put('noboss', grp('JgPlain')); to.put('low', us.get('uLow').Id); to.put('tgtLow', us.get('tgtLow').Id);
        for (String t : new List<String>{ 'Role', 'RoleAndSubordinates', 'RoleAndSubordinatesInternal' }) try { to.put(t, roleGroup(t, 'JgOther')); } catch (Exception e) { s += '\nno' + t + '=' + err(e); }
        for (Group g : [SELECT Id, Type FROM Group WHERE Type IN ('AllCustomerPortal', 'PRMOrganization', 'Organization', 'CSPPortal')]) to.put(g.Type, g.Id);
        if (us.containsKey('portal')) { Id r = [SELECT UserRoleId FROM User WHERE Id = :us.get('portal').Id].UserRoleId; if (r != null) for (Group g : [SELECT Id, Type FROM Group WHERE RelatedId = :r]) to.put('home' + g.Type, g.Id); }
        for (String n : to.keySet()) l.add(new JgNO__c(Name = n, OwnerId = us.get('plain').Id));
        Database.insert(l, AccessLevel.SYSTEM_MODE);
        for (JgNO__c x : l) { try { Database.insert(share(x.Id, to.get(x.Name), 'Read'), AccessLevel.SYSTEM_MODE); } catch (Exception e) { s += '\nerr' + x.Name + '=' + err(e); } }
        for (String reader : readers) s += '\n' + reader + '=' + see(us.get(reader), l, 'Name');
        throw new JgException('JGROWS' + s);
    }
    // Accounts that open through a team or through a child of somebody else.
    public static void accounts(String reader, String portal) {
        people(portal); String s = ''; Map<String, Account> m = new Map<String, Account>(); Id plain = us.get('plain').Id;
        for (String n : new List<String>{ 'team', 'teamEdit', 'teamLow', 'caseQueue', 'caseGroup', 'caseLow', 'conLow', 'oppLow', 'shGroup', 'shRole', 'own', 'none' }) m.put(n, new Account(Name = n, OwnerId = n == 'own' ? us.get('uLow').Id : plain));
        Database.insert(m.values(), AccessLevel.SYSTEM_MODE);
        Id rd = us.get(reader).Id; Id low = us.get('uLow').Id;
        try { Database.insert(new AccountTeamMember(AccountId = m.get('team').Id, UserId = rd, TeamMemberRole = 'Account Manager'), AccessLevel.SYSTEM_MODE); } catch (Exception e) { s += '\nteam=' + err(e); }
        try { Database.insert(new AccountTeamMember(AccountId = m.get('teamEdit').Id, UserId = rd, TeamMemberRole = 'Account Manager', AccountAccessLevel = 'Edit'), AccessLevel.SYSTEM_MODE); } catch (Exception e) { s += '\nteamEdit=' + err(e); }
        try { Database.insert(new AccountTeamMember(AccountId = m.get('teamLow').Id, UserId = low, TeamMemberRole = 'Account Manager'), AccessLevel.SYSTEM_MODE); } catch (Exception e) { s += '\nteamLow=' + err(e); }
        try {
            Case q = new Case(Subject = 'q', AccountId = m.get('caseQueue').Id, OwnerId = [SELECT Id FROM Group WHERE DeveloperName = 'JgQue' AND Type = 'Queue'].Id); Case g = new Case(Subject = 'g', AccountId = m.get('caseGroup').Id, OwnerId = plain);
            Database.insert(new List<SObject>{ q, g, new Case(Subject = 'l', AccountId = m.get('caseLow').Id, OwnerId = low), new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1), AccountId = m.get('oppLow').Id, OwnerId = low) }, AccessLevel.SYSTEM_MODE);
            Database.insert(new CaseShare(CaseId = g.Id, UserOrGroupId = grp('JgTgt'), CaseAccessLevel = 'Read'), AccessLevel.SYSTEM_MODE);
        } catch (Exception e) { s += '\ncase=' + err(e); }
        try { Database.insert(new Contact(LastName = 'l', AccountId = m.get('conLow').Id, OwnerId = low), AccessLevel.SYSTEM_MODE); } catch (Exception e) { s += '\ncon=' + err(e); }
        try { Database.insert(new AccountShare(AccountId = m.get('shGroup').Id, UserOrGroupId = grp('JgTgt'), AccountAccessLevel = 'Read', OpportunityAccessLevel = 'None', CaseAccessLevel = 'None'), AccessLevel.SYSTEM_MODE); Database.insert(new AccountShare(AccountId = m.get('shRole').Id, UserOrGroupId = roleGroup('Role', 'JgOther'), AccountAccessLevel = 'Read', OpportunityAccessLevel = 'None', CaseAccessLevel = 'None'), AccessLevel.SYSTEM_MODE); } catch (Exception e) { s += '\nshare=' + err(e); }
        User admin = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
        System.runAs(admin) { try { insert new GroupMember(GroupId = [SELECT Id FROM Group WHERE DeveloperName = 'JgQue' AND Type = 'Queue'].Id, UserOrGroupId = rd); } catch (Exception e) { s += '\nqueue=' + err(e); } }
        throw new JgException('JGROWS\nsee=' + see(us.get(reader), m.values(), 'Name') + s);
    }
    public static void members(String portal) {
        people(portal); String s = ''; User admin = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()]; Id who = us.get('portal').Id;
        System.runAs(admin) {
            for (String g : new List<String>{ 'JgPlain', 'JgQue' }) {
                GroupMember m = new GroupMember(GroupId = grp(g), UserOrGroupId = who);
                Database.SaveResult r = Database.insert(m, false); s += '\n' + g + '=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields());
                if (!r.isSuccess()) { try { insert m; s += '\n' + g + 'All=ok'; } catch (Exception e) { s += '\n' + g + 'All=' + err(e); } }
            }
        }
        JgNO__c x = new JgNO__c(Name = 'x'); Database.insert(x, AccessLevel.SYSTEM_MODE); Database.SaveResult r = Database.insert(share(x.Id, who, 'Read'), false, AccessLevel.SYSTEM_MODE);
        s += '\nshare=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields());
        throw new JgException('JGROWS' + s);
    }
}
