@IsTest public without sharing class ShKit {
    public static Map<String, User> us = new Map<String, User>(); static Map<String, Id> gr = new Map<String, Id>();
    public class ShException extends Exception {}
    static String err(Exception e) { return '!' + e.getTypeName() + ':' + e.getMessage().left(160); }
    // noRole, member, ruler, crit, src and other have no role. none, read and edit have a role that gives the owner of an Account that access to its children; boss is above them. other owns what nobody else does.
    static void people() {
        Map<String, Id> roles = new Map<String, Id>(); for (UserRole r : [SELECT Id, DeveloperName FROM UserRole]) roles.put(r.DeveloperName, r.Id);
        for (Group g : [SELECT Id, DeveloperName FROM Group WHERE Type = 'Regular']) gr.put(g.DeveloperName, g.Id);
        Id p = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id;
        for (String k : new List<String>{ 'noRole', 'member', 'ruler', 'crit', 'src', 'other', 'none', 'read', 'edit', 'boss' }) us.put(k, new User(LastName = k, Alias = k, Email = 'x@example.invalid', Username = k + Crypto.getRandomLong() + '@example.invalid', ProfileId = p, UserRoleId = roles.get('Sh' + k.capitalize()), TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'));
        User admin = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
        System.runAs(admin) {
            Database.insert(us.values(), AccessLevel.SYSTEM_MODE);
            List<GroupMember> gm = new List<GroupMember>(); Map<String, String> inGroup = new Map<String, String>{ 'member' => 'ShGrp', 'ruler' => 'ShRuleT', 'crit' => 'ShCritT', 'src' => 'ShSrc' };
            for (String k : inGroup.keySet()) gm.add(new GroupMember(GroupId = gr.get(inGroup.get(k)), UserOrGroupId = us.get(k).Id)); Database.insert(gm, AccessLevel.SYSTEM_MODE);
        }
    }
    static SObject child(String kind, String name, Id acc, Id owner) {
        if (kind == 'Contact') return new Contact(LastName = name, AccountId = acc, OwnerId = owner);
        if (kind == 'Case') return new Case(Subject = name, AccountId = acc, OwnerId = owner);
        return new Opportunity(Name = name, AccountId = acc, OwnerId = owner, StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1));
    }
    static SObject share(String kind, Id rec, Id who, String level) { SObject s = Schema.getGlobalDescribe().get(kind + 'Share').newSObject(); s.put(kind + 'Id', rec); s.put('UserOrGroupId', who); s.put(kind + 'AccessLevel', level); return s; }
    static String see(String reader, Map<String, SObject> recs) {
        List<Id> ids = new List<Id>(); for (SObject r : recs.values()) ids.add(r.Id);
        Id uid = us.get(reader).Id; Map<Id, String> lv = new Map<Id, String>(); Map<String, Set<Id>> hits;
        for (UserRecordAccess a : [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId IN :ids WITH SYSTEM_MODE]) lv.put(a.RecordId, a.MaxAccessLevel);
        System.runAs(us.get(reader)) { hits = ShSee.hits(ids); }
        List<String> l = new List<String>();
        for (String n : recs.keySet()) { Id i = recs.get(n).Id; l.add(n + ' ' + (hits.get('sharing').contains(i) ? 's' : '-') + (hits.get('user').contains(i) ? 'u' : '-') + (ShSee.refused != null ? 'x' : hits.get('enforced').contains(i) ? 'e' : '-') + ' ' + lv.get(i)); }
        return '\n' + reader + ': ' + String.join(l, ' | ');
    }
    // One child of an Account that the reader does not own is opened by a grant.
    public static void grant(String kind, String how) {
        people(); String s = ''; Id other = us.get('other').Id; List<String> readers = new List<String>{ 'noRole' };
        Account a = new Account(Name = 'a', OwnerId = other); Account b = new Account(Name = 'b', OwnerId = other); Database.insert(new List<Account>{ a, b }, AccessLevel.SYSTEM_MODE);
        Map<String, SObject> m = new Map<String, SObject>{ 'account' => a, 'child' => child(kind, how == 'criteriaRule' ? 'crit' : 'c', a.Id, how == 'ownerRule' ? us.get('src').Id : other), 'sibling' => child(kind, 'sibling', a.Id, other), 'otherKind' => child(kind == 'Contact' ? 'Case' : 'Contact', 'k', a.Id, other) };
        for (String n : new List<String>{ 'child', 'sibling', 'otherKind' }) Database.insert(m.get(n), AccessLevel.SYSTEM_MODE);
        Id c = m.get('child').Id;
        try {
            if (how == 'userRead' || how == 'removed' || how == 'moved') {
                SObject x = share(kind, c, us.get('noRole').Id, 'Read'); Database.insert(x, AccessLevel.SYSTEM_MODE);
                if (how == 'removed') Database.delete(x, AccessLevel.SYSTEM_MODE);
                if (how == 'moved') { SObject y = m.get('child').getSObjectType().newSObject(c); y.put('AccountId', b.Id); Database.update(y, AccessLevel.SYSTEM_MODE); m.put('newAccount', b); }
            }
            if (how == 'userEdit') Database.insert(share(kind, c, us.get('noRole').Id, 'Edit'), AccessLevel.SYSTEM_MODE);
            if (how == 'groupRead') { readers = new List<String>{ 'member' }; Database.insert(share(kind, c, gr.get('ShGrp'), 'Read'), AccessLevel.SYSTEM_MODE); }
            if (how == 'roleRead') { readers = new List<String>{ 'read', 'boss' }; Id r = us.get('read').UserRoleId; Database.insert(share(kind, c, [SELECT Id FROM Group WHERE Type = 'Role' AND RelatedId = :r].Id, 'Read'), AccessLevel.SYSTEM_MODE); }
            if (how == 'userBelow') { readers = new List<String>{ 'none', 'boss' }; Database.insert(share(kind, c, us.get('none').Id, 'Read'), AccessLevel.SYSTEM_MODE); }
            if (how == 'ownerRule') readers = new List<String>{ 'ruler' };
            if (how == 'criteriaRule') readers = new List<String>{ 'crit' };
            if (how == 'ownChild') { SObject y = m.get('child').getSObjectType().newSObject(c); y.put('OwnerId', us.get('noRole').Id); Database.update(y, AccessLevel.SYSTEM_MODE); }
            if (how == 'team') { SObject t = Schema.getGlobalDescribe().get('OpportunityTeamMember').newSObject(); t.put('OpportunityId', c); t.put('UserId', us.get('noRole').Id); t.put('TeamMemberRole', 'Account Manager'); t.put('OpportunityAccessLevel', 'Read'); Database.insert(t, AccessLevel.SYSTEM_MODE); }
        } catch (Exception e) { s += '\n' + err(e); }
        for (String r : readers) s += see(r, m);
        throw new ShException('SHROWS' + s);
    }
    // The reader owns the Account, another user its children.
    public static void owner(String reader, String how) {
        people(); String s = ''; Id other = us.get('other').Id;
        Account a = new Account(Name = 'a', OwnerId = how == 'inserted' ? us.get(reader).Id : other); Database.insert(a, AccessLevel.SYSTEM_MODE);
        Map<String, SObject> m = new Map<String, SObject>{ 'account' => a };
        for (String k : new List<String>{ 'Contact', 'Case', 'Opportunity' }) { SObject c = child(k, 'c', a.Id, other); Database.insert(c, AccessLevel.SYSTEM_MODE); m.put(k, c); }
        if (how == 'transferred') Database.update(new Account(Id = a.Id, OwnerId = us.get(reader).Id), AccessLevel.SYSTEM_MODE);
        s += see(reader, m); if (us.get(reader).UserRoleId != null) s += see('boss', m);
        System.runAs(us.get(reader)) {
            for (String k : new List<String>{ 'Contact', 'Case', 'Opportunity' }) { SObject y = m.get(k).getSObjectType().newSObject(m.get(k).Id); y.put('Description', 'x'); try { Database.update(y, AccessLevel.USER_MODE); s += '\nedit ' + k + ' ok'; } catch (Exception e) { s += '\nedit ' + k + ' ' + err(e); } }
        }
        throw new ShException('SHROWS' + s);
    }
}
