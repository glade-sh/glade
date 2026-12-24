@IsTest public class OaKit {
    static Integer users = 0;
    public static User person(String setName, Id roleId) {
        users++;
        User u = new User(ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id, UserRoleId = roleId, LastName = 'Oa', Alias = 'oa' + users, Email = 'oa@example.invalid', Username = 'oa' + users + 'x' + System.currentTimeMillis() + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        insert u;
        if (setName != null) insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :setName].Id);
        return u;
    }
    static SObject make(String name, Map<String, Object> values) {
        SObject o = Schema.getGlobalDescribe().get(name).newSObject();
        for (String f : values.keySet()) o.put(f, values.get(f));
        return o;
    }
    // One master per way the user can reach it, in the order of the labels.
    public static Map<String, Id> masters(String name, Id who, Id boss) {
        Map<String, Id> out = new Map<String, Id>();
        List<String> ways = name == 'OaWrite__c' ? new List<String>{'own', 'none'} : name == 'OaRead__c' ? new List<String>{'own', 'none', 'edit'} : new List<String>{'own', 'none', 'read', 'edit'};
        if (boss != null) ways.add('below');
        for (String way : ways) {
            SObject o = make(name, new Map<String, Object>{'Name' => way});
            if (way == 'own') o.put('OwnerId', who);
            if (way == 'below') o.put('OwnerId', boss);
            insert o;
            out.put(way, o.Id);
            if (way == 'read' || way == 'edit') insert make(name.replace('__c', '__Share'), new Map<String, Object>{'ParentId' => o.Id, 'UserOrGroupId' => who, 'AccessLevel' => way == 'read' ? 'Read' : 'Edit'});
        }
        return out;
    }
    public static Map<String, Id> details(String name, Id who, Id below) {
        Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get(name).getDescribe().fields.getMap();
        String first = String.valueOf(fields.get('M1__c').getDescribe().getReferenceTo()[0]);
        Map<String, Id> up = first == 'OaPrivE__c' ? details(first, who, below) : masters(first, who, below);
        Map<String, Id> second = fields.containsKey('m2__c') ? masters('OaOther__c', who, below) : null;
        Map<String, Id> out = new Map<String, Id>();
        for (String way : up.keySet()) {
            if (!fields.containsKey('m2__c')) {
                SObject o = make(name, new Map<String, Object>{'Name' => way, 'M1__c' => up.get(way)}); insert o; out.put(way, o.Id);
                continue;
            }
            for (String other : second.keySet()) {
                SObject o = make(name, new Map<String, Object>{'Name' => way + '+' + other, 'M1__c' => up.get(way), 'M2__c' => second.get(other)}); insert o; out.put(way + '+' + other, o.Id);
            }
        }
        return out;
    }
    static String flags(UserRecordAccess a) {
        if (a == null) return 'norow';
        return (a.HasReadAccess ? 'R' : '-') + (a.HasEditAccess ? 'E' : '-') + (a.HasDeleteAccess ? 'D' : '-') + (a.HasTransferAccess ? 'T' : '-') + (a.HasAllAccess ? 'A' : '-') + '/' + a.MaxAccessLevel;
    }
    public static Map<Id, String> direct(List<Id> ids, Id who) {
        Map<Id, String> out = new Map<Id, String>();
        for (UserRecordAccess a : [SELECT RecordId, HasReadAccess, HasEditAccess, HasDeleteAccess, HasTransferAccess, HasAllAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :who AND RecordId IN :ids]) out.put(a.RecordId, flags(a));
        return out;
    }
    public static Map<Id, String> related(String name, List<Id> ids) {
        Map<Id, String> out = new Map<Id, String>();
        for (SObject o : Database.query('SELECT Id, UserRecordAccess.HasReadAccess, UserRecordAccess.HasEditAccess, UserRecordAccess.HasDeleteAccess, UserRecordAccess.HasTransferAccess, UserRecordAccess.HasAllAccess, UserRecordAccess.MaxAccessLevel FROM ' + name + ' WHERE Id IN :ids')) out.put(o.Id, flags((UserRecordAccess) o.getSObject('UserRecordAccess')));
        return out;
    }
    public static String look(String setName, String name) {
        User u; User low;
        System.runAs(new User(Id = UserInfo.getUserId())) { u = person(setName, null); }
        Map<String, Id> made = details(name, u.Id, null);
        return show(name, made, u);
    }
    // The user holds the role above the owner of the master 'below'.
    public static String above(String setName, String name) {
        User u; User low;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            UserRole top = new UserRole(Name = 'OaTop'); insert top;
            UserRole sub = new UserRole(Name = 'OaSub', ParentRoleId = top.Id); insert sub;
            u = person(setName, top.Id); low = person(setName, sub.Id);
        }
        Map<String, Id> made = details(name, u.Id, low.Id);
        Map<String, Id> few = new Map<String, Id>{'below' => made.get(made.containsKey('below') ? 'below' : 'below+below')};
        return show(name, few, u);
    }
    static String show(String name, Map<String, Id> made, User u) {
        Map<Id, String> asked = direct(made.values(), u.Id), self, related;
        System.runAs(u) { self = direct(made.values(), u.Id); related = related(name, made.values()); }
        List<String> out = new List<String>();
        for (String way : made.keySet()) {
            Id i = made.get(way);
            String a = asked.get(i), b = self.get(i), c = related.get(i);
            out.add(way + '=' + a + (b == a ? '' : ' self:' + b) + (c == a ? '' : ' rel:' + c));
        }
        return 'OA|' + String.join(out, ' ');
    }
    public static String admin(String name) {
        User u;
        System.runAs(new User(Id = UserInfo.getUserId())) { u = person(null, null); }
        Map<String, Id> made = details(name, u.Id, null);
        Map<Id, String> self = direct(made.values(), UserInfo.getUserId()), related = related(name, made.values());
        List<String> out = new List<String>();
        for (String way : made.keySet()) out.add(way + '=' + self.get(made.get(way)) + ' rel:' + related.get(made.get(way)));
        return 'OA|' + String.join(out, ' ');
    }
}
