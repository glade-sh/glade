@IsTest private without sharing class OwnerProbe {
    static Map<String,Id> groups = new Map<String,Id>();
    static {
        for (Group g : [SELECT Id, DeveloperName FROM Group]) groups.put(g.DeveloperName, g.Id);
    }
    static GroupMember member(String groupName, Id who) {
        return new GroupMember(GroupId = groups.get(groupName), UserOrGroupId = who);
    }
    static User person(String key, Id profile, Id role) {
        String mail = key + Crypto.getRandomLong() + '@example.invalid';
        return new User(LastName = key, Alias = key.left(8), Username = mail, Email = mail,
            ProfileId = profile, UserRoleId = role, TimeZoneSidKey = 'America/Los_Angeles',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
    }
    @TestSetup static void people() {
        Map<String,Id> roles = new Map<String,Id>();
        for (UserRole r : [SELECT Id, DeveloperName FROM UserRole]) roles.put(r.DeveloperName, r.Id);
        Id profile = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id;
        Map<String,User> users = new Map<String,User>();
        for (String key : new List<String>{'SourceRole','SourceChild','SourceLead','ReaderRole','EditorRole',
                 'ReaderChild','directOwner','nestedOwner','outsideOwner','readGroup','editGroup','nestedReader','outside','tree'}) {
            users.put(key, person(key, profile, roles.get(key)));
        }
        User admin = [SELECT Id, UserRoleId FROM User WHERE Id = :UserInfo.getUserId()];
        System.runAs(admin) {
            if (admin.UserRoleId == null) { admin.UserRoleId = roles.get('SourceLead'); update admin; }
            insert users.values();
        }
        User portal = person('external', [SELECT Id FROM Profile WHERE Name = 'Customer Community Plus User'].Id, null);
        System.runAs(admin) {
            Account home = new Account(Name = 'home');
            insert home;
            Contact c = new Contact(LastName = 'home', AccountId = home.Id);
            insert c;
            portal.ContactId = c.Id;
            insert portal;
        }
        System.runAs(admin) {
            insert new List<GroupMember>{
                member('SourceSet', users.get('directOwner').Id), member('SourceSet', groups.get('SourceInner')),
                member('SourceInner', users.get('nestedOwner').Id), member('ReaderSet', users.get('readGroup').Id),
                member('ReaderSet', groups.get('ReaderInner')), member('ReaderInner', users.get('nestedReader').Id),
                member('ReaderSet', portal.Id), member('EditorSet', users.get('editGroup').Id),
                member('TreeSet', users.get('tree').Id)};
        }
    }
    static String observe(User who, String obj, List<Id> ids) {
        String s;
        System.runAs(who) {
            s = 'with=' + ObserveWith.checkRows(obj, ids, AccessLevel.SYSTEM_MODE)
                + '|without=' + ObserveWithout.checkRows(obj, ids, AccessLevel.SYSTEM_MODE)
                + '|user=' + ObserveWithout.checkRows(obj, ids, AccessLevel.USER_MODE);
        }
        Map<Id,String> access = new Map<Id,String>();
        Id uid = who.Id;
        for (UserRecordAccess a : [SELECT RecordId, HasReadAccess, HasEditAccess FROM UserRecordAccess
                WHERE UserId = :uid AND RecordId IN :ids WITH SYSTEM_MODE]) {
            access.put(a.RecordId, a.HasEditAccess ? 'E' : (a.HasReadAccess ? 'R' : '-'));
        }
        s += '|access=';
        for (Id i : ids) s += access.containsKey(i) ? access.get(i) : '?';
        String parent = obj + 'Id', level = obj + 'AccessLevel';
        List<String> shares = new List<String>();
        for (SObject row : Database.query('SELECT ' + parent + ', RowCause, ' + level + ' FROM ' + obj
                + 'Share WHERE ' + parent + ' IN :ids WITH SYSTEM_MODE')) {
            shares.add(ids.indexOf((Id)row.get(parent)) + ':' + row.get('RowCause') + ':' + row.get(level));
        }
        shares.sort();
        return s + '|shares=' + String.join(shares, ',');
    }
    static void probe(String obj, String kind, String reader) {
        Map<String,User> users = new Map<String,User>();
        for (User u : [SELECT Id, LastName, UserRoleId, ProfileId, UserType, ContactId FROM User]) users.put(u.LastName, u);
        List<Id> owners = new List<Id>();
        for (String key : new List<String>{'SourceRole','SourceChild','directOwner','nestedOwner','outsideOwner'}) {
            owners.add(users.get(key).Id);
        }
        if (kind != 'child' && (obj == 'Case' || obj == 'Lead')) owners.add(groups.get('OutsideQueue'));
        List<Account> parents = new List<Account>();
        if (kind == 'child') {
            for (Id owner : owners) parents.add(new Account(Name = 'parent', OwnerId = owner));
        } else if (kind == 'linked') {
            parents.add(new Account(Name = 'linked', OwnerId = owners[4]));
        }
        if (!parents.isEmpty()) insert parents;
        List<SObject> records = new List<SObject>();
        for (Integer i = 0; i < owners.size(); i++) {
            SObject row;
            if (obj == 'Account') row = new Account(Name = 'a');
            if (obj == 'Case') row = new Case(Subject = 'c', Status = 'New', Origin = 'Phone');
            if (obj == 'Opportunity') row = new Opportunity(Name = 'o', CloseDate = Date.today(), StageName = 'Prospecting');
            if (obj == 'Lead') row = new Lead(LastName = 'l', Company = 'company');
            if (obj == 'Contact') row = new Contact(LastName = 'c');
            row.put('OwnerId', kind == 'child' ? owners[4] : owners[i]);
            if (kind == 'child') row.put('AccountId', parents[i].Id);
            if (kind == 'linked') row.put('AccountId', parents[0].Id);
            records.add(row);
        }
        insert records;
        List<Id> ids = new List<Id>();
        for (SObject row : records) ids.add(row.Id);
        if (kind == 'control') {
            System.runAs(users.get('outsideOwner')) {
                String own = ObserveWith.checkRows(obj, ids, AccessLevel.SYSTEM_MODE);
                System.assertEquals('1', own.substring(4, 5));
                System.assertEquals('1', own.substring(ids.size() + 5, ids.size() + 6));
                System.assertEquals(ids.size(), ObserveWithout.countRows(obj, ids));
            }
            return;
        }
        User who = users.get(reader);
        String outcome = observe(who, obj, ids);
        if (kind == 'move') {
            records[2].put('OwnerId', owners[4]);
            records[4].put('OwnerId', owners[2]);
            update new List<SObject>{records[2], records[4]};
            outcome += '|moved=' + observe(who, obj, ids);
            System.runAs(new User(Id = UserInfo.getUserId())) { insert member('EditorSet', who.Id); }
            outcome += '|joined=' + observe(who, obj, ids);
        }
        System.assert(false, outcome);
    }
    __METHODS__
}
