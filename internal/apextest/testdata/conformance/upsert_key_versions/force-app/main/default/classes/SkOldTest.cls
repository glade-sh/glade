@IsTest private class SkOldTest {
    static String q(Object o) { return SkSeen.q(o); }
    static void go(String f, List<String> stored, List<String> v, Boolean see) {
        for (String s : stored) { SeKey__c a = new SeKey__c(Name = 'stored', Note__c = 'old'); a.put(f, s); insert a; } List<SeKey__c> l = new List<SeKey__c>(); for (String s : v) { SeKey__c x = new SeKey__c(Name = 'sent', Note__c = 'new'); x.put(f, s); l.add(x); }
        SkSeen.l.clear(); List<String> o = new List<String>(); Schema.SObjectField k = SeKey__c.SObjectType.getDescribe().fields.getMap().get(f);
        try { for (Database.UpsertResult r : Database.upsert(l, k, false)) o.add(r.isSuccess() ? (r.isCreated() ? 'created' : 'updated') : r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '} ' + r.getErrors()[0].getFields()); } catch (Exception e) { o.add('!' + e.getTypeName() + ' ' + e.getMessage()); }
        List<String> s = new List<String>(); for (SeKey__c z : [SELECT Note__c, KeyI__c, KeyS__c, KeyN__c FROM SeKey__c ORDER BY CreatedDate, Id]) s.add(q(z.get(f)) + '/' + z.Note__c); s.sort(); List<String> n = new List<String>(); for (String t : v) n.add(q(t)); List<String> m = new List<String>(); for (SeKey__c x : l) m.add(q(x.get(f)));
        System.assert(false, 'OBS sent ' + String.join(n, ',') + ': ' + String.join(o, ' / ') + ' | stored ' + String.join(s, ' ') + (see ? ' | caller has ' + String.join(m, ',') + ' | ' + String.join(SkSeen.l, '; ') : ''));
    }
    @IsTest static void trail_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc ' }, false); }
    @IsTest static void lead_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ ' abc' }, false); }
    @IsTest static void upper_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'ABC' }, false); }
    @IsTest static void two_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'new', 'NEW ' }, false); }
    @IsTest static void twosame_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'new', 'new' }, false); }
    @IsTest static void trail_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc ' }, false); }
    @IsTest static void lead_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ ' abc' }, false); }
    @IsTest static void upper_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'ABC' }, false); }
    @IsTest static void two_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'new', 'NEW ' }, false); }
    @IsTest static void twosame_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'new', 'new' }, false); }
    @IsTest static void trail_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc ' }, false); }
    @IsTest static void lead_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ ' abc' }, false); }
    @IsTest static void upper_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'ABC' }, false); }
    @IsTest static void two_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'new', 'NEW ' }, false); }
    @IsTest static void twosame_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'new', 'new' }, false); }
}
