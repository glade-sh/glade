@IsTest
private class FdFlowTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void go(String cause, Integer n, String which, Boolean atomic) {
        List<FdSrc__c> l = new List<FdSrc__c>(); List<Integer> bads = new List<Integer>();
        for (Integer i = 0; i < n; i++) { Boolean bad = which == 'all' || which == 'mid' && i == n / 2 || which == 'alt' && Math.mod(i, 2) == 1; if (bad) bads.add(i); l.add(new FdSrc__c(Name = (bad && cause == 'flow' ? 'bad' : 'r') + i)); }
        insert l; List<FdKid__c> kids = new List<FdKid__c>(); if (cause == 'child') for (Integer i : bads) kids.add(new FdKid__c(Name = 'k' + i, Src__c = l[i].Id)); insert kids;
        FgState.log.clear(); FgState.counter = 0; mark(); Map<String, Integer> res = new Map<String, Integer>();
        try { for (Database.DeleteResult s : Database.delete(l, atomic)) put(res, s.isSuccess() ? 'ok' : err(s.getErrors()[0]).replaceAll('\\b[rk][0-9]+\\b', 'X')); } catch (DmlException e) { put(res, 'caught ' + e.getNumDml() + ' ' + e.getDmlType(0).name() + ' ' + e.getDmlMessage(0).replaceAll('\\b[rk][0-9]+\\b', 'X')); }
        String use = used(); Map<String, Integer> counts = new Map<String, Integer>(); for (FdLog__c g : [SELECT Count__c FROM FdLog__c ORDER BY Count__c]) put(counts, 'count ' + g.Count__c.intValue());
        System.assert(false, 'OBS ' + use + ' trigger=' + String.join(FgState.log, ',') + ' counter=' + FgState.counter + ' logs=' + [SELECT COUNT() FROM FdLog__c] + ' [' + note(counts) + '] left=' + [SELECT COUNT() FROM FdSrc__c] + ' result=[' + note(res) + ']');
    }
    @IsTest static void flow_2_none() { go('flow', 2, 'none', false); }
    @IsTest static void flow_2_mid() { go('flow', 2, 'mid', false); }
    @IsTest static void flow_2_alt() { go('flow', 2, 'alt', false); }
    @IsTest static void flow_2_all() { go('flow', 2, 'all', false); }
    @IsTest static void flow_3_none() { go('flow', 3, 'none', false); }
    @IsTest static void flow_3_mid() { go('flow', 3, 'mid', false); }
    @IsTest static void flow_3_alt() { go('flow', 3, 'alt', false); }
    @IsTest static void flow_3_all() { go('flow', 3, 'all', false); }
    @IsTest static void flow_200_none() { go('flow', 200, 'none', false); }
    @IsTest static void flow_200_mid() { go('flow', 200, 'mid', false); }
    @IsTest static void flow_200_alt() { go('flow', 200, 'alt', false); }
    @IsTest static void flow_200_all() { go('flow', 200, 'all', false); }
    @IsTest static void flow_201_none() { go('flow', 201, 'none', false); }
    @IsTest static void flow_201_mid() { go('flow', 201, 'mid', false); }
    @IsTest static void flow_201_alt() { go('flow', 201, 'alt', false); }
    @IsTest static void flow_201_all() { go('flow', 201, 'all', false); }
    @IsTest static void flow_3_mid_atomic() { go('flow', 3, 'mid', true); }
}
