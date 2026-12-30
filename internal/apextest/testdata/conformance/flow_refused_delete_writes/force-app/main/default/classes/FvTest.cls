@IsTest
private class FvTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void go(String mode, Boolean bad, Boolean atomic) {
        List<FvPar__c> l = new List<FvPar__c>(); for (String n : new List<String>{ 'A', 'B', 'C' }) l.add(new FvPar__c(Name = n == 'B' && bad ? 'badB' : n, Mode__c = mode)); insert l;
        List<FvKid__c> k = new List<FvKid__c>(); for (FvPar__c p : l) k.add(new FvKid__c(Name = (p.Name == 'badB' ? 'badkid' : 'kid' + p.Name), Par__c = p.Id)); insert k;
        FvState.log.clear(); List<String> res = new List<String>(); mark();
        try { List<Database.DeleteResult> rs = Database.delete(l, atomic); for (Integer i = 0; i < 3; i++) res.add(l[i].Name + (rs[i].isSuccess() ? ' ok' : ' ' + rs[i].getErrors().size() + ' ' + err(rs[i].getErrors()[0]))); }
        catch (DmlException e) { res.add('caught ' + e.getNumDml()); for (Integer i = 0; i < e.getNumDml(); i++) res.add('index ' + e.getDmlIndex(i) + ' ' + e.getDmlType(i).name() + ' ' + e.getDmlMessage(i) + ' ' + e.getDmlFieldNames(i)); }
        String use = used(); List<String> left = new List<String>(); for (FvPar__c p : [SELECT Name FROM FvPar__c ORDER BY Name]) left.add(p.Name); for (FvKid__c x : [SELECT Name, Note__c, Par__c FROM FvKid__c ORDER BY Name]) left.add(x.Name + '/' + x.Note__c + (x.Par__c == null ? '/no parent' : '')); for (FvLog__c g : [SELECT Name FROM FvLog__c ORDER BY Name]) left.add('log ' + g.Name);
        System.assert(false, 'OBS [' + String.join(res, ' | ') + '] ' + use + ' triggers ' + String.join(FvState.log, ',') + ' left [' + String.join(left, ', ') + ']');
    }
    @IsTest static void same_bad_partial() { go('same', true, false); }
    @IsTest static void same_bad_atomic() { go('same', true, true); }
    @IsTest static void same_good_partial() { go('same', false, false); }
    @IsTest static void same_good_atomic() { go('same', false, true); }
    @IsTest static void own_bad_partial() { go('own', true, false); }
    @IsTest static void own_bad_atomic() { go('own', true, true); }
    @IsTest static void own_good_partial() { go('own', false, false); }
    @IsTest static void own_good_atomic() { go('own', false, true); }
    @IsTest static void log_bad_partial() { go('log', true, false); }
    @IsTest static void log_bad_atomic() { go('log', true, true); }
    @IsTest static void log_good_partial() { go('log', false, false); }
    @IsTest static void log_good_atomic() { go('log', false, true); }
    @IsTest static void gone_bad_partial() { go('gone', true, false); }
    @IsTest static void gone_bad_atomic() { go('gone', true, true); }
    @IsTest static void gone_good_partial() { go('gone', false, false); }
    @IsTest static void gone_good_atomic() { go('gone', false, true); }
}
