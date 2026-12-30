@IsTest
private class FtTextTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static String form(String v, Id i) { return v == null ? 'null' : v.length() + (v == String.valueOf(i) ? ' same as 18' : v == String.valueOf(i).left(15) ? ' same as 15' : ' other'); }
    static void go(Integer n) {
        List<FtSrc__c> l = new List<FtSrc__c>(); for (Integer i = 0; i < n; i++) l.add(new FtSrc__c(Name = 's' + i)); insert l; List<FtRow__c> rows = new List<FtRow__c>();
        for (FtSrc__c s : l) { String i = s.Id; for (String k : new List<String>{ 'p15', 'p18', 'd15', 'd18' }) rows.add(new FtRow__c(Name = k, Src__c = s.Id, ByRec__c = k.endsWith('15') ? i.left(15) : i)); s.Mode__c = 'go'; } insert rows;
        String got = 'done'; try { update l; } catch (DmlException e) { got = e.getDmlType(0).name() + ' ' + e.getDmlMessage(0); }
        List<String> o = new List<String>();
        for (FtSrc__c s : [SELECT Id, Own__c FROM FtSrc__c ORDER BY Name LIMIT 1]) o.add('before-save text ' + form(s.Own__c, s.Id));
        for (FtRow__c x : [SELECT Src__c, ByRec__c, ByGet__c, ByVar__c, ByFormula__c FROM FtRow__c WHERE Name = 'made' ORDER BY CreatedDate, Id LIMIT 1]) o.add('from $Record.Id ' + form(x.ByRec__c, x.Src__c) + '; from Get.Id ' + form(x.ByGet__c, x.Src__c) + '; variable ' + form(x.ByVar__c, x.Src__c) + '; formula ' + form(x.ByFormula__c, x.Src__c));
        Map<Id, FtRow__c> made = new Map<Id, FtRow__c>([SELECT Id FROM FtRow__c WHERE Name = 'made']);
        for (FtRow__c x : [SELECT ByMade__c, ByLookup__c FROM FtRow__c WHERE Name = 'second' ORDER BY Id LIMIT 1]) o.add('from a created Id ' + (x.ByMade__c == null ? 'null' : form(x.ByMade__c, (Id) x.ByMade__c)) + '; from OwnerId ' + (x.ByLookup__c == null ? 'null' : form(x.ByLookup__c, UserInfo.getUserId())));
        Map<String, Integer> c = new Map<String, Integer>(); for (FtRow__c x : [SELECT Counts__c FROM FtRow__c WHERE Name = 'counts']) put(c, x.Counts__c); o.add('counts ' + note(c));
        Map<String, Integer> h = new Map<String, Integer>(); for (FtRow__c x : [SELECT Name, Hit__c FROM FtRow__c WHERE Name IN ('p15', 'p18', 'd15', 'd18') ORDER BY Name]) put(h, x.Name + ' ' + x.Hit__c); o.add('rows ' + note(h));
        System.assert(false, 'OBS ' + got + ' | ' + String.join(o, ' | '));
    }
    @IsTest static void one() { go(1); }
    @IsTest static void three() { go(3); }
}
