@IsTest
private class FzTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static String shorten(List<String> l) { return l.size() > 8 ? l.size() + ' names from ' + l[0] + (new Set<String>(l).contains('B') ? ' with B' : ' without B') : String.join(l, ','); }
    static void group(Map<String, List<String>> m, String k, String n) { if (!m.containsKey(k)) m.put(k, new List<String>()); m.get(k).add(n); }
    static void go(String mode, String data, Boolean atomic) {
        List<String> names = new List<String>{ 'A', 'B', 'C' }; if (data.startsWith('many')) { names = new List<String>(); for (Integer i = 0; i < 201; i++) names.add(i == 100 ? 'B' : 'N' + String.valueOf(i).leftPad(3, '0')); }
        List<FzSrc__c> l = new List<FzSrc__c>(); List<FzKid__c> k = new List<FzKid__c>();
        for (String n : names) {
            String g = data.startsWith('shared') ? 'S' : data == 'mixed' ? (n == 'C' ? 'T' : 'S') : n; l.add(new FzSrc__c(Name = n, Mode__c = mode, Grp__c = g));
            if (data.startsWith('shared') || data == 'mixed') continue; if (n == 'B' && data == 'nokid') continue;
            k.add(new FzKid__c(Name = (n == 'B' && data.endsWith('bad') ? 'bad' : n == 'B' && data == 'boom' ? 'boom' : 'kid') + n, Key__c = n));
        }
        if (data.startsWith('shared')) k.add(new FzKid__c(Name = (data == 'sharedbad' ? 'bad' : data == 'sharedpick' ? 'pick' : 'kid') + 'S', Key__c = 'S'));
        if (data == 'mixed') { k.add(new FzKid__c(Name = 'kidS', Key__c = 'S')); k.add(new FzKid__c(Name = 'kidT1', Key__c = 'T')); k.add(new FzKid__c(Name = 'kidT2', Key__c = 'T')); }
        insert k; Boolean remove = mode.startsWith('bd'); if (remove) insert l;
        FzState.log.clear(); Map<String, List<String>> res = new Map<String, List<String>>(); Test.startTest(); mark();
        try {
            if (remove) { List<Database.DeleteResult> rs = Database.delete(l, atomic); for (Integer i = 0; i < rs.size(); i++) group(res, rs[i].isSuccess() ? 'ok' : rs[i].getErrors().size() + ' ' + err(rs[i].getErrors()[0]), l[i].Name); }
            else { List<Database.SaveResult> rs = Database.insert(l, atomic); for (Integer i = 0; i < rs.size(); i++) group(res, rs[i].isSuccess() ? 'ok' : rs[i].getErrors().size() + ' ' + err(rs[i].getErrors()[0]), l[i].Name); }
        } catch (DmlException e) { for (Integer i = 0; i < e.getNumDml(); i++) group(res, 'caught ' + e.getDmlType(i).name() + ' ' + e.getDmlMessage(i) + ' ' + e.getDmlFieldNames(i), names[e.getDmlIndex(i)]); }
        String use = used(); List<String> o = new List<String>(); for (String x : res.keySet()) o.add(shorten(res.get(x)) + ' ' + x);
        Map<String, List<String>> g = new Map<String, List<String>>(); for (FzSrc__c x : [SELECT Name FROM FzSrc__c ORDER BY Name]) group(g, 'src', x.Name); for (FzKid__c x : [SELECT Name, Note__c FROM FzKid__c ORDER BY Name]) group(g, 'kids', x.Name + '/' + x.Note__c); for (FzLog__c x : [SELECT Name, Of__c, Num__c, Text__c FROM FzLog__c ORDER BY Name, Of__c]) group(g, 'log ' + x.Name + (x.Num__c == null ? '' : ' count ' + x.Num__c) + (x.Text__c == null ? '' : ' {' + x.Text__c + '}'), x.Of__c);
        List<String> s = new List<String>(); for (String x : g.keySet()) { if (x == 'kids' && g.get(x).size() > 8) { Integer n = 0; String b = 'gone'; for (String y : g.get(x)) { if (!y.endsWith('/null')) n++; if (y.startsWith('badB') || y.startsWith('kidB')) b = y; } s.add('kids ' + g.get(x).size() + ', with a note ' + n + ', ' + b); } else s.add(x + ' ' + shorten(g.get(x))); }
        System.assert(false, 'OBS [' + String.join(o, ' | ') + '] ' + use + ' triggers ' + String.join(FzState.log, ',') + ' stored [' + String.join(s, ' | ') + ']');
    }
    @IsTest static void same_bad_partial() { go('same', 'bad', false); }
    @IsTest static void same_bad_atomic() { go('same', 'bad', true); }
    @IsTest static void same_good_partial() { go('same', 'good', false); }
    @IsTest static void same_good_atomic() { go('same', 'good', true); }
    @IsTest static void same_sharedbad_partial() { go('same', 'sharedbad', false); }
    @IsTest static void same_sharedbad_atomic() { go('same', 'sharedbad', true); }
    @IsTest static void same_shared_partial() { go('same', 'shared', false); }
    @IsTest static void same_shared_atomic() { go('same', 'shared', true); }
    @IsTest static void own_bad_partial() { go('own', 'bad', false); }
    @IsTest static void own_bad_atomic() { go('own', 'bad', true); }
    @IsTest static void own_good_partial() { go('own', 'good', false); }
    @IsTest static void own_good_atomic() { go('own', 'good', true); }
    @IsTest static void own_sharedpick_partial() { go('own', 'sharedpick', false); }
    @IsTest static void own_sharedpick_atomic() { go('own', 'sharedpick', true); }
    @IsTest static void own_shared_partial() { go('own', 'shared', false); }
    @IsTest static void own_shared_atomic() { go('own', 'shared', true); }
    @IsTest static void own_boom_partial() { go('own', 'boom', false); }
    @IsTest static void own_boom_atomic() { go('own', 'boom', true); }
    @IsTest static void own_manybad_partial() { go('own', 'manybad', false); }
    @IsTest static void own_manybad_atomic() { go('own', 'manybad', true); }
    @IsTest static void own_many_partial() { go('own', 'many', false); }
    @IsTest static void own_many_atomic() { go('own', 'many', true); }
    @IsTest static void ref_bad_partial() { go('ref', 'bad', false); }
    @IsTest static void ref_bad_atomic() { go('ref', 'bad', true); }
    @IsTest static void ref_good_partial() { go('ref', 'good', false); }
    @IsTest static void ref_good_atomic() { go('ref', 'good', true); }
    @IsTest static void refown_bad_partial() { go('refown', 'bad', false); }
    @IsTest static void refown_bad_atomic() { go('refown', 'bad', true); }
    @IsTest static void refown_good_partial() { go('refown', 'good', false); }
    @IsTest static void refown_good_atomic() { go('refown', 'good', true); }
    @IsTest static void del_bad_partial() { go('del', 'bad', false); }
    @IsTest static void del_bad_atomic() { go('del', 'bad', true); }
    @IsTest static void del_good_partial() { go('del', 'good', false); }
    @IsTest static void del_good_atomic() { go('del', 'good', true); }
    @IsTest static void del_nokid_partial() { go('del', 'nokid', false); }
    @IsTest static void del_nokid_atomic() { go('del', 'nokid', true); }
    @IsTest static void del_sharedbad_partial() { go('del', 'sharedbad', false); }
    @IsTest static void del_sharedbad_atomic() { go('del', 'sharedbad', true); }
    @IsTest static void del_shared_partial() { go('del', 'shared', false); }
    @IsTest static void del_shared_atomic() { go('del', 'shared', true); }
    @IsTest static void del_boom_partial() { go('del', 'boom', false); }
    @IsTest static void del_boom_atomic() { go('del', 'boom', true); }
    @IsTest static void del_manybad_partial() { go('del', 'manybad', false); }
    @IsTest static void del_manybad_atomic() { go('del', 'manybad', true); }
    @IsTest static void del_many_partial() { go('del', 'many', false); }
    @IsTest static void del_many_atomic() { go('del', 'many', true); }
    @IsTest static void delref_bad_partial() { go('delref', 'bad', false); }
    @IsTest static void delref_bad_atomic() { go('delref', 'bad', true); }
    @IsTest static void delref_good_partial() { go('delref', 'good', false); }
    @IsTest static void delref_good_atomic() { go('delref', 'good', true); }
    @IsTest static void delref_nokid_partial() { go('delref', 'nokid', false); }
    @IsTest static void delref_nokid_atomic() { go('delref', 'nokid', true); }
    @IsTest static void ownget_bad_partial() { go('ownget', 'bad', false); }
    @IsTest static void ownget_bad_atomic() { go('ownget', 'bad', true); }
    @IsTest static void ownget_good_partial() { go('ownget', 'good', false); }
    @IsTest static void ownget_good_atomic() { go('ownget', 'good', true); }
    @IsTest static void bdown_bad_partial() { go('bdown', 'bad', false); }
    @IsTest static void bdown_bad_atomic() { go('bdown', 'bad', true); }
    @IsTest static void bdown_good_partial() { go('bdown', 'good', false); }
    @IsTest static void bdown_good_atomic() { go('bdown', 'good', true); }
    @IsTest static void bdown_boom_partial() { go('bdown', 'boom', false); }
    @IsTest static void bdown_boom_atomic() { go('bdown', 'boom', true); }
    @IsTest static void bddel_bad_partial() { go('bddel', 'bad', false); }
    @IsTest static void bddel_bad_atomic() { go('bddel', 'bad', true); }
    @IsTest static void bddel_good_partial() { go('bddel', 'good', false); }
    @IsTest static void bddel_good_atomic() { go('bddel', 'good', true); }
    @IsTest static void delN_good_partial() { go('delN', 'good', false); }
    @IsTest static void delN_good_atomic() { go('delN', 'good', true); }
    @IsTest static void delN_shared_partial() { go('delN', 'shared', false); }
    @IsTest static void delN_shared_atomic() { go('delN', 'shared', true); }
    @IsTest static void delN_mixed_partial() { go('delN', 'mixed', false); }
    @IsTest static void delN_mixed_atomic() { go('delN', 'mixed', true); }
    @IsTest static void sameN_good_partial() { go('sameN', 'good', false); }
    @IsTest static void sameN_good_atomic() { go('sameN', 'good', true); }
    @IsTest static void sameN_shared_partial() { go('sameN', 'shared', false); }
    @IsTest static void sameN_shared_atomic() { go('sameN', 'shared', true); }
    @IsTest static void sameN_mixed_partial() { go('sameN', 'mixed', false); }
    @IsTest static void sameN_mixed_atomic() { go('sameN', 'mixed', true); }
}
