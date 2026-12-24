@IsTest public class XhKit {
    static Integer users = 0;
    static User owner, below; static Account home; static Contact person; static UserRole low, high;
    static List<String> notes = new List<String>();
    static User make(String profile, Id roleId, Id contactId) {
        users++;
        User u = new User(ProfileId = [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id, UserRoleId = roleId, ContactId = contactId, LastName = 'Xh', Alias = 'xh' + users, Email = 'xh@example.invalid', Username = 'xh' + users + 'x' + Math.abs(Crypto.getRandomInteger()) + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        insert u;
        return u;
    }
    static Boolean save(String way, SObject o) {
        try { insert o; return true; } catch (Exception e) { notes.add(way + ':' + (e instanceof DmlException ? String.valueOf(((DmlException) e).getDmlType(0)) : e.getTypeName())); return false; }
    }
    static SObject row(String name, String way) { SObject o = Schema.getGlobalDescribe().get(name).newSObject(); o.put('Name', 'xh ' + way); return o; }
    static SObject share(String master, Id parent, Id who, String level) {
        SObject s = Schema.getGlobalDescribe().get(master == 'Account' ? 'AccountShare' : master.replace('__c', '__Share')).newSObject();
        s.put(master == 'Account' ? 'AccountId' : 'ParentId', parent); s.put('UserOrGroupId', who);
        s.put(master == 'Account' ? 'AccountAccessLevel' : 'AccessLevel', level);
        if (master == 'Account') s.put('OpportunityAccessLevel', 'None');
        return s;
    }
    static Group make(String way, String kind, String queueFor, Id member) {
        Group g = new Group(Name = 'xh ' + way, DeveloperName = 'xh' + way, Type = kind); insert g;
        if (kind == 'Queue') insert new QueueSobject(QueueId = g.Id, SobjectType = queueFor);
        if (member != null) save(way, new GroupMember(GroupId = g.Id, UserOrGroupId = member));
        return g;
    }
    // Masters that a grant other than a share to the user himself opens. The
    // way names the grant; "none" and the ways ending in No open nothing.
    public static void check(String profile, String master) {
        Boolean portal = profile != 'Standard User';
        high = new UserRole(Name = 'XhHigh'); insert high;
        low = new UserRole(Name = 'XhLow', ParentRoleId = high.Id); insert low;
        owner = make('System Administrator', high.Id, null);
        System.runAs(new User(Id = UserInfo.getUserId())) { insert new PermissionSetAssignment(AssigneeId = owner.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XhAdmin'].Id); }
        System.runAs(owner) { home = new Account(Name = 'xh home'); insert home; person = new Contact(LastName = 'xh', AccountId = home.Id); insert person; }
        User u;
        Map<String, Group> groups = new Map<String, Group>();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            u = make(profile, portal ? null : high.Id, portal ? person.Id : null);
            below = make('Standard User', low.Id, null);
            insert new List<PermissionSetAssignment>{ new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XhFull'].Id), new PermissionSetAssignment(AssigneeId = below.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XhFull'].Id) };
            if (!portal) insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'XhChildren'].Id);
            groups.put('groupRead', make('groupRead', 'Regular', null, u.Id));
            groups.put('groupEdit', make('groupEdit', 'Regular', null, u.Id));
            groups.put('groupNo', make('groupNo', 'Regular', null, null));
            if (master != 'Account') { groups.put('queueYes', make('queueYes', 'Queue', master, u.Id)); groups.put('queueNo', make('queueNo', 'Queue', master, null)); }
            if (master == 'XhO__c') save('rule', new GroupMember(GroupId = [SELECT Id FROM Group WHERE DeveloperName = 'XhRule'].Id, UserOrGroupId = u.Id));
        }
        Map<String, SObject> masters = new Map<String, SObject>();
        System.runAs(owner) {
            SObject none = row(master, 'none'); insert none; masters.put('none', none);
            for (String way : groups.keySet()) {
                SObject o = row(master, way);
                if (way.startsWith('queue')) o.put('OwnerId', groups.get(way).Id);
                insert o;
                if (!way.startsWith('queue') && !save(way + 'Share', share(master, o.Id, groups.get(way).Id, way == 'groupEdit' ? 'Edit' : 'Read'))) continue;
                masters.put(way, o);
            }
            if (master == 'XhW__c') { SObject o = row(master, 'set'); o.put('A__c', home.Id); insert o; masters.put('set', o); }
            SObject o = row(master, 'below'); o.put('OwnerId', below.Id); insert o; masters.put('below', o);
            if (master == 'Account') {
                for (String way : new List<String>{ 'viaContact', 'viaCase', 'viaOpportunity' }) {
                    Account a = new Account(Name = 'xh ' + way); insert a;
                    if (save(way, way == 'viaContact' ? (SObject) new Contact(LastName = 'xh', AccountId = a.Id, OwnerId = u.Id) : way == 'viaCase' ? (SObject) new Case(Subject = 'xh', AccountId = a.Id, OwnerId = u.Id) : (SObject) new Opportunity(Name = 'xh', AccountId = a.Id, OwnerId = u.Id, StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1)))) masters.put(way, a);
                }
            }
        }
        List<String> kinds = new List<String>{ master, master.replace('__c', '') + 'dE__c', master.replace('__c', '') + 'dR__c' };
        if (master == 'Account') kinds = new List<String>{ master, 'XhAdE__c', 'XhAdR__c' };
        List<String> out = new List<String>();
        for (String way : masters.keySet()) {
            String line = '';
            for (String kind : kinds) {
                Map<String, SObject> rows = new Map<String, SObject>();
                if (kind == master) rows.put('m', masters.get(way));
                else {
                    SObject other = row(kind, way), mine = row(kind, way); other.put('M1__c', masters.get(way).Id); mine.put('M1__c', masters.get(way).Id);
                    System.runAs(owner) { insert other; }
                    rows.put('d', other);
                    System.runAs(u) { if (add(mine)) rows.put('i', mine); }
                }
                System.runAs(u) {
                    for (String who : rows.keySet()) {
                        Id i = rows.get(who).Id;
                        List<Id> ids = new List<Id>{ i };
                        UserRecordAccess a = [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :u.Id AND RecordId = :i];
                        line += (line == '' ? '' : ',') + (kind == master ? '' : kind.contains('dE__') ? 'E' : 'R') + who + ':' + XhWith.count('SELECT COUNT() FROM ' + kind + ' WHERE Id IN :ids', ids) + a.MaxAccessLevel;
                    }
                }
            }
            out.add(way + '=' + line);
        }
        notes.sort();
        System.assert(false, 'XH ' + String.join(out, ' ') + ' notes ' + String.join(notes, ','));
    }
    static Boolean add(SObject o) { return XhWithout.add(o); }
}
