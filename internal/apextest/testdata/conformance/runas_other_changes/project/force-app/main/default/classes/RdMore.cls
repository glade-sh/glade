@IsTest
public class RdMore {
    static List<String> r = new List<String>();
    static PermissionSet ps;
    static User actor(String profile) {
        User u = new User(Username = 'probe.' + System.now().getTime() + '@example.invalid', Alias = 'probe', Email = 'probe@example.invalid', LastName = 'Probe', ProfileId = [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        ps = new PermissionSet(Name = 'ProbeGrant', Label = 'Probe Grant');
        insert ps;
        return u;
    }
    static ObjectPermissions op(String name) { return new ObjectPermissions(ParentId = ps.Id, SObjectType = name, PermissionsRead = true); }
    static void assign(User u) { insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = ps.Id); }
    static void look(String at, String name) {
        Schema.DescribeSObjectResult d = Schema.getGlobalDescribe().get(name).getDescribe();
        r.add(at + ' ' + d.isAccessible() + '/' + d.isCreateable());
    }
    static void token(String at) {
        r.add(at + ' ' + ProbeItem__c.SObjectType.getDescribe().isAccessible() + '/' + ProbeItem__c.SObjectType.getDescribe().isCreateable());
    }
    static void field(String at) { r.add(at + ' ' + ProbeItem__c.Extra__c.getDescribe().isAccessible()); }
    static User me = new User(Id = UserInfo.getUserId());
    static void done() { System.assert(false, 'got ' + String.join(r, ';')); }
    static void see(String at, String how, String name) { if (how == 'token') { token(at); } else { look(at, name); } }
    static void between(String what) {
        if (what == 'relationships') { Account.SObjectType.getDescribe().getChildRelationships(); }
        if (what == 'type') { Type t = Type.forName('Work' + 'Order'); r.add('type ' + (t != null)); Object o = t == null ? null : t.newInstance(); }
    }
    static void rest(User u, String how, String name) {
        see('same', how, name);
        System.runAs(u) { see('nested', how, name); }
        see('back', how, name);
    }
    public static void granted(String how, String name, Boolean first, String what) {
        User u = actor('Minimum Access - Salesforce'); assign(u);
        System.runAs(u) {
            if (first) { see('before', how, name); }
            System.runAs(me) { insert op(name); }
            between(what);
            rest(u, how, name);
        }
        System.runAs(u) { see('next', how, name); }
        done();
    }
    public static void assigned(String how, String name, Boolean first) {
        User u = actor('Minimum Access - Salesforce'); insert op(name);
        System.runAs(u) {
            if (first) { see('before', how, name); }
            System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = ps.Id); }
            rest(u, how, name);
        }
        System.runAs(u) { see('next', how, name); }
        done();
    }
    public static void unassigned(String how, String name, Boolean first) {
        User u = actor('Minimum Access - Salesforce'); insert op(name);
        PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = ps.Id); insert a;
        System.runAs(u) {
            if (first) { see('before', how, name); }
            System.runAs(me) { delete a; }
            rest(u, how, name);
        }
        System.runAs(u) { see('next', how, name); }
        done();
    }
    public static void promoted(String how, String name, Boolean first) {
        User u = actor('Minimum Access - Salesforce'); Id admin = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1].Id;
        System.runAs(u) {
            if (first) { see('before', how, name); }
            System.runAs(me) { update new User(Id = u.Id, ProfileId = admin); }
            rest(u, how, name);
        }
        System.runAs(u) { see('next', how, name); }
        done();
    }
}
