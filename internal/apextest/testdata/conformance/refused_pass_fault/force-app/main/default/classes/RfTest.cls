@IsTest
private class RfTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void go(String mode, Integer n, Integer kids, Boolean atomic) {
        List<RfKid__c> k = new List<RfKid__c>(); for (Integer i = 0; i < kids; i++) k.add(new RfKid__c(Name = 'kid' + i, Key__c = 'k' + i)); insert k;
        List<RfSrc__c> l = new List<RfSrc__c>(); for (Integer i = 1; i <= n; i++) l.add(new RfSrc__c(Name = 'v' + String.valueOf(i).leftPad(2, '0'), Mode__c = mode, Key__c = 'k' + Math.mod(i - 1, kids)));
        RfState.log.clear(); Map<String, Integer> res = new Map<String, Integer>(); List<String> bad = new List<String>(); mark();
        try { List<Database.SaveResult> rs = Database.insert(l, atomic); for (Integer i = 0; i < n; i++) { if (rs[i].isSuccess()) put(res, 'ok'); else { put(res, err(rs[i].getErrors()[0])); bad.add(l[i].Name); } } }
        catch (DmlException e) { for (Integer i = 0; i < e.getNumDml(); i++) { put(res, 'caught ' + e.getDmlType(i).name() + ' ' + e.getDmlMessage(i)); bad.add('index ' + e.getDmlIndex(i)); } }
        String use = used(); List<String> ok = new List<String>(), fault = new List<String>(), child = new List<String>(); Set<String> texts = new Set<String>();
        for (RfLog__c x : [SELECT Name, Of__c, Text__c FROM RfLog__c ORDER BY Of__c]) { if (x.Name == 'ok') ok.add(x.Of__c); else { fault.add(x.Of__c); texts.add(x.Text__c); } } for (RfKid__c x : [SELECT Name, Note__c FROM RfKid__c ORDER BY Name]) child.add(x.Name + '=' + x.Note__c);
        System.assert(false, 'OBS [' + note(res) + '] refused ' + bad + ' ' + use + ' | saved ' + [SELECT COUNT() FROM RfSrc__c] + ' | child ' + child + ' | ok path ' + (ok.size() == n ? 'all' : String.valueOf(ok)) + ' | fault path ' + (fault.size() == n ? 'all' : String.valueOf(fault)) + ' texts ' + texts.size() + ' ' + texts + ' | order ' + String.join(RfState.log, ', '));
    }
    @IsTest static void filter_12_partial() { go('filter', 12, 1, false); }
    @IsTest static void filter_12_atomic() { go('filter', 12, 1, true); }
    @IsTest static void filter_13_partial() { go('filter', 13, 1, false); }
    @IsTest static void filter_13_atomic() { go('filter', 13, 1, true); }
    @IsTest static void filter_14_partial() { go('filter', 14, 1, false); }
    @IsTest static void filter_14_atomic() { go('filter', 14, 1, true); }
    @IsTest static void record_12_partial() { go('record', 12, 1, false); }
    @IsTest static void record_12_atomic() { go('record', 12, 1, true); }
    @IsTest static void record_13_partial() { go('record', 13, 1, false); }
    @IsTest static void record_13_atomic() { go('record', 13, 1, true); }
    @IsTest static void record_14_partial() { go('record', 14, 1, false); }
    @IsTest static void record_14_atomic() { go('record', 14, 1, true); }
    @IsTest static void noFault_12_partial() { go('noFault', 12, 1, false); }
    @IsTest static void noFault_12_atomic() { go('noFault', 12, 1, true); }
    @IsTest static void noFault_13_partial() { go('noFault', 13, 1, false); }
    @IsTest static void noFault_13_atomic() { go('noFault', 13, 1, true); }
    @IsTest static void noFault_14_partial() { go('noFault', 14, 1, false); }
    @IsTest static void noFault_14_atomic() { go('noFault', 14, 1, true); }
    @IsTest static void filter_two_kids_13_partial() { go('filter', 13, 2, false); }
    @IsTest static void filter_two_kids_13_atomic() { go('filter', 13, 2, true); }
    @IsTest static void filter_two_kids_14_partial() { go('filter', 14, 2, false); }
    @IsTest static void filter_two_kids_14_atomic() { go('filter', 14, 2, true); }
}
