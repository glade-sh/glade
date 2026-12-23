@IsTest
public class RdFrame {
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
    static void change(String verb, SObject row) {
        try { if (verb == 'insert') { insert row; } else if (verb == 'update') { update row; } else { delete row; } r.add(verb + ' ok'); }
        catch (Exception e) { r.add(verb + ' ' + e.getTypeName() + ':' + e.getMessage().left(60)); }
    }
    static void done() { System.assert(false, 'RD|' + String.join(r, ';')); }
    public static void inserted(String profile, String name) {
        User u = actor(profile); assign(u);
        System.runAs(u) { look('before', name); change('insert', op(name)); look('same', name); System.runAs(u) { look('nested', name); } look('back', name); }
        System.runAs(u) { look('next', name); } done();
    }
    public static void updated(String profile, String name) {
        User u = actor(profile); ObjectPermissions o = op(name); insert o; assign(u);
        System.runAs(u) { look('before', name); o.PermissionsCreate = true; change('update', o); look('same', name); System.runAs(u) { look('nested', name); } look('back', name); }
        System.runAs(u) { look('next', name); } done();
    }
    public static void deleted(String profile, String name) {
        User u = actor(profile); ObjectPermissions o = op(name); insert o; assign(u);
        System.runAs(u) { look('before', name); change('delete', o); look('same', name); System.runAs(u) { look('nested', name); } look('back', name); }
        System.runAs(u) { look('next', name); } done();
    }
    public static void late(String profile, String name) {
        User u = actor(profile); ObjectPermissions o = op(name); insert o; assign(u);
        System.runAs(u) { change('delete', o); look('same', name); System.runAs(u) { look('nested', name); } look('back', name); }
        System.runAs(u) { look('next', name); } done();
    }
    public static void tokens(String profile) {
        User u = actor(profile); ObjectPermissions o = op('ProbeItem__c'); insert o; assign(u);
        System.runAs(u) { token('before'); change('delete', o); token('same'); System.runAs(u) { token('nested'); } token('back'); }
        System.runAs(u) { token('next'); } done();
    }
    public static void fields(String profile) {
        User u = actor(profile); insert op('ProbeItem__c'); assign(u);
        System.runAs(u) { field('before'); change('insert', new FieldPermissions(ParentId = ps.Id, SObjectType = 'ProbeItem__c', Field = 'ProbeItem__c.Extra__c', PermissionsRead = true)); field('same'); System.runAs(u) { field('nested'); } field('back'); }
        System.runAs(u) { field('next'); } done();
    }
    public static void byOther(String profile, String name) {
        User u = actor(profile); ObjectPermissions o = op(name); insert o; assign(u); User me = new User(Id = UserInfo.getUserId());
        System.runAs(u) { look('before', name); System.runAs(me) { change('delete', o); } look('back', name); System.runAs(u) { look('nested', name); } look('again', name); }
        System.runAs(u) { look('next', name); } done();
    }
    public static void fieldByOther(String profile) {
        User u = actor(profile); insert op('ProbeItem__c'); assign(u); User me = new User(Id = UserInfo.getUserId());
        System.runAs(u) { field('before'); System.runAs(me) { change('insert', new FieldPermissions(ParentId = ps.Id, SObjectType = 'ProbeItem__c', Field = 'ProbeItem__c.Extra__c', PermissionsRead = true)); } field('back'); System.runAs(u) { field('nested'); } field('again'); }
        System.runAs(u) { field('next'); } done();
    }
}
