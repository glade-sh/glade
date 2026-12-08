public without sharing class EvPub {
    public static final List<String> NOTES = new List<String>{'fut', 'que', 'chain', 'fin'};
    public static void seedRunner() {
        Database.insert(new Account(Name = 'OBS-SEED'), AccessLevel.SYSTEM_MODE);
        Database.insert(new Probe__c(Name = 'seed0', Val__c = 'v'), AccessLevel.SYSTEM_MODE);
    }
    public static void publishAll() {
        for (String n : NOTES) { System.assert(EventBus.publish(new Evt__e(Note__c = n)).isSuccess()); }
    }
    public static void live() { seedRunner(); publishAll(); }
    public static String observations() {
        Map<String, Object> results = new Map<String, Object>();
        for (Account a : (List<Account>) Database.query('SELECT Name, Description FROM Account WHERE Name LIKE \'OBS:%\' ORDER BY Name', AccessLevel.SYSTEM_MODE)) {
            Map<String, Object> m = (Map<String, Object>) JSON.deserializeUntyped(a.Description);
            Map<String, Object> shortm = new Map<String, Object>();
            for (String k : m.keySet()) { shortm.put(k, m.get(k)); }
            results.put(a.Name.substring(4), shortm);
        }
        return JSON.serialize(results);
    }
    public static String expected() {
        return 'fut:trigger,fut:future,que:trigger,que:queueable,chain:trigger,chain:queueable,chain:child,fin:trigger,fin:queueable,fin:finalizer';
    }
    public static String stages() {
        List<String> names = new List<String>();
        for (Account a : (List<Account>) Database.query('SELECT Name FROM Account WHERE Name LIKE \'OBS:%\' ORDER BY Name', AccessLevel.SYSTEM_MODE)) { names.add(a.Name.substring(4)); }
        return String.join(names, ',');
    }
    public static User makeUser() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        User u = new User(Alias = 'g2pu', LastName = 'RunAs', Email = 'g2pu@example.invalid', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US',
            TimeZoneSidKey = 'GMT', ProfileId = p.Id, Username = 'g2pu.' + UserInfo.getOrganizationId() + '@example.invalid');
        System.runAs(new User(Id = UserInfo.getUserId())) { insert u; }
        return u;
    }
}
