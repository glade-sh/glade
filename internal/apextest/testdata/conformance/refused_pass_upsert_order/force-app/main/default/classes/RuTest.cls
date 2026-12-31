@IsTest
private class RuTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void go(String shape, Integer n, Boolean byKey, Boolean atomic) {
        RuPar__c p = new RuPar__c(Name = 'parent'); insert p; List<RuSrc__c> l = new List<RuSrc__c>(), old = new List<RuSrc__c>(); List<Boolean> isNew = new List<Boolean>();
        for (Integer i = 1; i <= n; i++) {
            Boolean fresh = shape == 'new' || shape == 'mixed' && Math.mod(i, 2) == 1 || shape == 'newFirst' && i <= n / 2 || shape == 'storedFirst' && i > n / 2;
            RuSrc__c s = new RuSrc__c(Name = (fresh ? 'n' : 's') + String.valueOf(i).leftPad(2, '0'), Ext__c = 'k' + i); isNew.add(fresh); l.add(s); if (!fresh) old.add(new RuSrc__c(Name = 'seed' + i, Ext__c = 'k' + i, Up__c = p.Id));
        }
        insert old; Map<String, Id> ids = new Map<String, Id>(); for (RuSrc__c s : old) ids.put(s.Ext__c, s.Id);
        for (RuSrc__c s : l) { s.Up__c = p.Id; s.Mode__c = 'go'; if (!byKey && ids.containsKey(s.Ext__c)) s.Id = ids.get(s.Ext__c); }
        List<String> names = new List<String>(); for (RuSrc__c s : l) names.add(s.Name);
        RuState.log.clear(); Map<String, List<String>> res = new Map<String, List<String>>(); mark();
        try { List<Database.UpsertResult> rs = byKey ? Database.upsert(l, RuSrc__c.Ext__c, atomic) : Database.upsert(l, atomic); for (Integer i = 0; i < n; i++) group(res, rs[i].isSuccess() ? (rs[i].isCreated() ? 'created' : 'updated') : rs[i].getErrors().size() + ' error, created ' + rs[i].isCreated() + ', ' + err(rs[i].getErrors()[0]), names[i]); }
        catch (DmlException e) { for (Integer i = 0; i < e.getNumDml(); i++) group(res, 'caught ' + e.getDmlType(i).name() + ' ' + e.getDmlMessage(i) + ' ' + e.getDmlFieldNames(i), 'index ' + e.getDmlIndex(i)); }
        String use = used(); List<String> o = new List<String>(); for (String k : res.keySet()) o.add(res.get(k).size() + ' rows ' + String.join(res.get(k), ',') + ': ' + k);
        List<String> kept = new List<String>(); for (RuSrc__c s : [SELECT Name FROM RuSrc__c WHERE Mode__c = 'go' ORDER BY Name]) kept.add(s.Name);
        String t = '[' + String.join(o, ' | ') + '] ' + use + ' | parent ' + [SELECT Note__c FROM RuPar__c WHERE Id = :p.Id].Note__c + ' | saved ' + kept.size() + ' of ' + n + ' | order ' + String.join(RuState.log, ', ');
        System.assert(false, 'OBS ' + t.replace(String.valueOf(p.Id), 'PARENT18').replace(String.valueOf(p.Id).left(15), 'PARENT15'));
    }
    static void group(Map<String, List<String>> m, String k, String n) { if (!m.containsKey(k)) m.put(k, new List<String>()); m.get(k).add(n); }
    @IsTest static void new_12_key_partial() { go('new', 12, true, false); }
    @IsTest static void new_12_key_atomic() { go('new', 12, true, true); }
    @IsTest static void new_12_id_partial() { go('new', 12, false, false); }
    @IsTest static void new_12_id_atomic() { go('new', 12, false, true); }
    @IsTest static void new_13_key_partial() { go('new', 13, true, false); }
    @IsTest static void new_13_key_atomic() { go('new', 13, true, true); }
    @IsTest static void new_13_id_partial() { go('new', 13, false, false); }
    @IsTest static void new_13_id_atomic() { go('new', 13, false, true); }
    @IsTest static void new_14_key_partial() { go('new', 14, true, false); }
    @IsTest static void new_14_key_atomic() { go('new', 14, true, true); }
    @IsTest static void new_14_id_partial() { go('new', 14, false, false); }
    @IsTest static void new_14_id_atomic() { go('new', 14, false, true); }
    @IsTest static void stored_12_key_partial() { go('stored', 12, true, false); }
    @IsTest static void stored_12_key_atomic() { go('stored', 12, true, true); }
    @IsTest static void stored_12_id_partial() { go('stored', 12, false, false); }
    @IsTest static void stored_12_id_atomic() { go('stored', 12, false, true); }
    @IsTest static void stored_13_key_partial() { go('stored', 13, true, false); }
    @IsTest static void stored_13_key_atomic() { go('stored', 13, true, true); }
    @IsTest static void stored_13_id_partial() { go('stored', 13, false, false); }
    @IsTest static void stored_13_id_atomic() { go('stored', 13, false, true); }
    @IsTest static void stored_14_key_partial() { go('stored', 14, true, false); }
    @IsTest static void stored_14_key_atomic() { go('stored', 14, true, true); }
    @IsTest static void stored_14_id_partial() { go('stored', 14, false, false); }
    @IsTest static void stored_14_id_atomic() { go('stored', 14, false, true); }
    @IsTest static void mixed_12_key_partial() { go('mixed', 12, true, false); }
    @IsTest static void mixed_12_key_atomic() { go('mixed', 12, true, true); }
    @IsTest static void mixed_12_id_partial() { go('mixed', 12, false, false); }
    @IsTest static void mixed_12_id_atomic() { go('mixed', 12, false, true); }
    @IsTest static void mixed_13_key_partial() { go('mixed', 13, true, false); }
    @IsTest static void mixed_13_key_atomic() { go('mixed', 13, true, true); }
    @IsTest static void mixed_13_id_partial() { go('mixed', 13, false, false); }
    @IsTest static void mixed_13_id_atomic() { go('mixed', 13, false, true); }
    @IsTest static void mixed_14_key_partial() { go('mixed', 14, true, false); }
    @IsTest static void mixed_14_key_atomic() { go('mixed', 14, true, true); }
    @IsTest static void mixed_14_id_partial() { go('mixed', 14, false, false); }
    @IsTest static void mixed_14_id_atomic() { go('mixed', 14, false, true); }
    @IsTest static void mixed_24_key_partial() { go('mixed', 24, true, false); }
    @IsTest static void mixed_24_key_atomic() { go('mixed', 24, true, true); }
    @IsTest static void mixed_24_id_partial() { go('mixed', 24, false, false); }
    @IsTest static void mixed_24_id_atomic() { go('mixed', 24, false, true); }
    @IsTest static void mixed_26_key_partial() { go('mixed', 26, true, false); }
    @IsTest static void mixed_26_key_atomic() { go('mixed', 26, true, true); }
    @IsTest static void mixed_26_id_partial() { go('mixed', 26, false, false); }
    @IsTest static void mixed_26_id_atomic() { go('mixed', 26, false, true); }
    @IsTest static void newFirst_14_key_partial() { go('newFirst', 14, true, false); }
    @IsTest static void newFirst_14_key_atomic() { go('newFirst', 14, true, true); }
    @IsTest static void newFirst_14_id_partial() { go('newFirst', 14, false, false); }
    @IsTest static void newFirst_14_id_atomic() { go('newFirst', 14, false, true); }
    @IsTest static void storedFirst_14_key_partial() { go('storedFirst', 14, true, false); }
    @IsTest static void storedFirst_14_key_atomic() { go('storedFirst', 14, true, true); }
    @IsTest static void storedFirst_14_id_partial() { go('storedFirst', 14, false, false); }
    @IsTest static void storedFirst_14_id_atomic() { go('storedFirst', 14, false, true); }
    @IsTest static void newFirst_26_key_partial() { go('newFirst', 26, true, false); }
    @IsTest static void newFirst_26_key_atomic() { go('newFirst', 26, true, true); }
    @IsTest static void newFirst_26_id_partial() { go('newFirst', 26, false, false); }
    @IsTest static void newFirst_26_id_atomic() { go('newFirst', 26, false, true); }
    @IsTest static void storedFirst_26_key_partial() { go('storedFirst', 26, true, false); }
    @IsTest static void storedFirst_26_key_atomic() { go('storedFirst', 26, true, true); }
    @IsTest static void storedFirst_26_id_partial() { go('storedFirst', 26, false, false); }
    @IsTest static void storedFirst_26_id_atomic() { go('storedFirst', 26, false, true); }
}
