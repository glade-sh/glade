@IsTest
private class FgFaultTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void go(String mode, Integer n, Boolean atomic, Integer bad) {
        List<FgSrc__c> l = new List<FgSrc__c>();
        for (Integer i = 0; i < n; i++) l.add(new FgSrc__c(Name = (i < bad ? 'bad' : 'r') + i, Mode__c = mode));
        FgState.log.clear(); String got = ''; mark(); Map<String, Integer> res = new Map<String, Integer>();
        try { for (Database.SaveResult s : Database.insert(l, atomic)) put(res, s.isSuccess() ? 'ok' : err(s.getErrors()[0])); } catch (DmlException e) { put(res, 'caught ' + e.getDmlType(0).name() + ' ' + e.getDmlMessage(0)); }
        String use = used(); Map<String, Integer> kinds = new Map<String, Integer>(); Set<Id> ids = new Map<Id, FgLog__c>([SELECT Id FROM FgLog__c]).keySet(); Set<String> names = new Set<String>(); for (FgSrc__c s : l) names.add(s.Name);
        for (FgLog__c g : [SELECT Name, Kind__c, Ref__c, Src__c, Src__r.Name FROM FgLog__c ORDER BY Id]) {
            String ref = g.Ref__c;
            if (ref == null) ref = 'null'; else if (ref == g.Name) ref = 'own name'; else if (names.contains(ref)) ref = 'other name';
            else if (ref.length() >= 15 && ref.startsWith(String.valueOf(FgLog__c.SObjectType.getDescribe().getKeyPrefix()))) { ref = 'id' + ref.length() + (ids.contains((Id) ref) ? ' kept' : ' gone'); }
            put(kinds, g.Kind__c + ' ref ' + ref);
        }
        System.assert(false, 'OBS ' + use + ' trigger=' + String.join(FgState.log, ',') + ' logs=[' + note(kinds) + '] result=[' + note(res) + ']');
    }
    @IsTest static void fault_1_atomic() { go('fault', 1, true, 0); }
    @IsTest static void fault_1_partial() { go('fault', 1, false, 0); }
    @IsTest static void fault_3_atomic() { go('fault', 3, true, 0); }
    @IsTest static void fault_3_partial() { go('fault', 3, false, 0); }
    @IsTest static void fault_200_atomic() { go('fault', 200, true, 0); }
    @IsTest static void fault_200_partial() { go('fault', 200, false, 0); }
    @IsTest static void fault_201_atomic() { go('fault', 201, true, 0); }
    @IsTest static void fault_201_partial() { go('fault', 201, false, 0); }
    @IsTest static void fault_1_bad1_atomic() { go('fault', 1, true, 1); }
    @IsTest static void fault_1_bad1_partial() { go('fault', 1, false, 1); }
    @IsTest static void fault_3_bad1_atomic() { go('fault', 3, true, 1); }
    @IsTest static void fault_3_bad1_partial() { go('fault', 3, false, 1); }
    @IsTest static void fault_200_bad2_atomic() { go('fault', 200, true, 2); }
    @IsTest static void fault_200_bad2_partial() { go('fault', 200, false, 2); }
    @IsTest static void fault_201_bad2_atomic() { go('fault', 201, true, 2); }
    @IsTest static void fault_201_bad2_partial() { go('fault', 201, false, 2); }
}
