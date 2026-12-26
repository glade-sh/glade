public without sharing class JlKit {
    public class JsException extends Exception {}
    public static final String ALIAS = 'jsuser';
    public static User a() { return [SELECT Id FROM User WHERE Alias = 'jsadm' WITH SYSTEM_MODE LIMIT 1]; }
    public static User u() { return [SELECT Id FROM User WHERE Alias = :ALIAS WITH SYSTEM_MODE LIMIT 1]; }
    public static void setup() {
        User admin = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId() LIMIT 1];
        User x;
        System.runAs(admin) {
            Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
            x = new User(ProfileId = p.Id, Alias = ALIAS, LastName = 'Js', Email = 'js@example.com', Username = 'js' + Crypto.getRandomLong() + '@example.com.js', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
            User y = new User(ProfileId = [SELECT Id FROM Profile WHERE Name = 'System Administrator'].Id, Alias = 'jsadm', LastName = 'Jsa', Email = 'js@example.com', Username = 'ja' + Crypto.getRandomLong() + '@example.com.js', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
            insert new List<User>{ x, y };
            Database.insert(new PermissionSetAssignment(AssigneeId = x.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'JsUse'].Id), AccessLevel.SYSTEM_MODE);
            Database.insert(new PermissionSetAssignment(AssigneeId = admin.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'JsAll'].Id), false);
        }
        List<JsP__c> ps = new List<JsP__c>();
        for (String n : new List<String>{ 'adm1', 'adm2', 'adm3', 'read', 'edit' }) ps.add(new JsP__c(Name = n, N__c = 1));
        for (String n : new List<String>{ 'own1', 'own2' }) ps.add(new JsP__c(Name = n, N__c = 1, OwnerId = x.Id));
        Database.insert(ps, AccessLevel.SYSTEM_MODE);
        Database.insert(new JsP__Share(ParentId = ps[3].Id, UserOrGroupId = x.Id, AccessLevel = 'Read'), AccessLevel.SYSTEM_MODE);
        Database.insert(new JsP__Share(ParentId = ps[4].Id, UserOrGroupId = x.Id, AccessLevel = 'Edit'), AccessLevel.SYSTEM_MODE);
        Database.insert(new List<JsR__c>{ new JsR__c(Name = 'r1', N__c = 1), new JsR__c(Name = 'r2', N__c = 1, OwnerId = x.Id) }, AccessLevel.SYSTEM_MODE);
        Database.insert(new JsN__c(Name = 'n1'), AccessLevel.SYSTEM_MODE);
        Database.insert(new List<JsC__c>{ new JsC__c(Name = 'cadm', P__c = ps[0].Id), new JsC__c(Name = 'cown', P__c = ps[5].Id), new JsC__c(Name = 'cread', P__c = ps[3].Id) }, AccessLevel.SYSTEM_MODE);
        Database.insert(new List<JsL__c>{ new JsL__c(Name = 'ladm', P__c = ps[0].Id), new JsL__c(Name = 'lown', P__c = ps[5].Id) }, AccessLevel.SYSTEM_MODE);
        Account a = new Account(Name = 'aadm'); Account o = new Account(Name = 'aown', OwnerId = x.Id);
        Database.insert(new List<Account>{ a, o }, AccessLevel.SYSTEM_MODE);
        Database.insert(new List<Contact>{ new Contact(LastName = 'kadm', AccountId = a.Id), new Contact(LastName = 'kown', AccountId = o.Id), new Contact(LastName = 'kloose') }, AccessLevel.SYSTEM_MODE);
        Database.insert(new Opportunity(Name = 'oadm', StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1)), AccessLevel.SYSTEM_MODE);
        Database.insert(new Case(Subject = 'sadm'), AccessLevel.SYSTEM_MODE);
    }
    public static Id id(String t, String n) { return Database.query('SELECT Id FROM ' + t + ' WHERE Name = :n WITH SYSTEM_MODE LIMIT 1')[0].Id; }
    public static List<Id> ids() { List<Id> r = new List<Id>(); for (JsP__c p : [SELECT Id FROM JsP__c WITH SYSTEM_MODE ORDER BY Name]) r.add(p.Id); return r; }
    public static String names(List<SObject> rows, String f) { List<String> r = new List<String>(); for (SObject o : rows) r.add(String.valueOf(o.get(f))); r.sort(); return String.join(r, ','); }
    public static String err(Exception e) { String m = e.getMessage().replace('\n', ' '); return '!' + e.getTypeName().substringAfterLast('.') + (e.getTypeName().contains('.') ? '' : e.getTypeName()) + ':' + m.left(70); }
    public static String sr(List<Database.SaveResult> r) { return r[0].isSuccess() ? 'ok' : r[0].getErrors()[0].getStatusCode().name(); }
    public static String sr(Database.SaveResult r) { return r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name(); }
    public static String ur(Database.UpsertResult r) { return r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name(); }
    public static String dr(Database.DeleteResult r) { return r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name(); }
}
