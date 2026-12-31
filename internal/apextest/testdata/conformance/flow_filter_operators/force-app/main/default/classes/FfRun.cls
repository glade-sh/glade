public class FfRun {
    static List<FfRow__c> all = new List<FfRow__c>(); static Map<Id, String> label = new Map<Id, String>(); static Map<String, String> faults = new Map<String, String>(); static Integer turn = 0;
    static String show(Object v) { return v == null ? 'NULL' : v instanceof Date ? String.valueOf((Date) v).left(10) : v instanceof Datetime ? ((Datetime) v).formatGmt('HH:mm:ss') : v == '' ? 'EMPTY' : v instanceof String && ((String) v).trim() != v ? '"' + v + '"' : String.valueOf(v); }
    static String hits(Set<Id> ids) { List<String> yes = new List<String>(), no = new List<String>(); for (FfRow__c r : all) { if (ids.contains(r.Id)) yes.add(label.get(r.Id)); else no.add(label.get(r.Id)); } return yes.isEmpty() ? '-' : no.isEmpty() ? 'ALL' : yes.size() > no.size() + 1 ? 'all but ' + String.join(no, ', ') : String.join(yes, ', '); }
    static String one(String src, String mode, String el, Object v) {
        SObject s = (SObject) Type.forName(src).newInstance(); String token = 't' + turn++; s.put('Name', token); s.put('Mode__c', mode); s.put('El__c', el); if (!src.startsWith('FfX')) s.put('V__c', v); FfAct.fired = null; FfAct.found = null;
        try { insert s; } catch (DmlException e) { return fault('save fails: ' + e.getDmlType(0).name() + ' ' + e.getDmlMessage(0)); }
        if (FfAct.fired == null) return 'no flow'; Set<Id> ids = new Set<Id>();
        if (FfAct.fired != 'rows' && FfAct.fired != 'done') return fault(FfAct.fired);
        if (el == 'get') { for (FfRow__c r : FfAct.found) ids.add(r.Id); return hits(ids); }
        if (el == 'update') { for (FfRow__c r : [SELECT Id FROM FfRow__c WHERE Note__c = :token]) ids.add(r.Id); return hits(ids); }
        ids.addAll(label.keySet()); for (FfRow__c r : [SELECT Id FROM FfRow__c]) ids.remove(r.Id); String h = hits(ids); if (!ids.isEmpty()) Database.undelete(new List<Id>(ids)); return h;
    }
    static String fault(String x) { x = x.replaceAll('Ff[XNO][A-Za-z0-9]+', 'FLOW').replaceAll('href=\'[^\']*\'', 'href=URL'); if (!faults.containsKey(x)) faults.put(x, 'F' + (faults.size() + 1)); return faults.get(x); }
    static String legend() { String o = ''; for (String x : faults.keySet()) o += ' || ' + faults.get(x) + ' = ' + x; return o; }
    static void add(String t, Object v, String name) { FfRow__c r = new FfRow__c(Name = name); r.put(t + '__c', v); all.add(r); }
    static void store() { insert all; for (FfRow__c r : all) label.put(r.Id, r.Name); }
    // part 1: $Record field, variable and the fixed values; part 2: formulas
    public static String go(String t, String op, String ver, String el, Integer part) {
        List<Object> rows, vals; List<String> fixed;
        if (t == 'Txt') { rows = new List<Object>{ 'xabc', 'abc', 'ABC', 'abcd', 'a%c', 'a_c', 'a\\c', 'a\'c', ' abc', '10', '9', '' }; vals = new List<Object>{ 'abc', 'ABC', 'bc', 'BC', 'B', 'a%', '%', 'a_', 'a\\', 'a\'', ' abc', 'abc ', '9', '' }; fixed = part == 1 ? new List<String>{ 'unset', 'emptyVar', 'litabc', 'litABC', 'litPct', 'litEmpty', 'emptyConst' } : new List<String>{ 'fmlNull', 'fmlEmpty' }; }
        if (t == 'Num') { rows = new List<Object>{ -5, 0, 5, 5.5, 10 }; vals = new List<Object>{ 5, 0, -5, 5.5, 7 }; fixed = part == 1 ? new List<String>{ 'unset', 'lit5', 'lit0' } : new List<String>{ 'fmlNull' }; }
        if (t == 'Dat') { rows = new List<Object>{ Date.newInstance(2026, 1, 1), Date.newInstance(2026, 6, 15), Date.newInstance(2026, 12, 31) }; vals = new List<Object>{ Date.newInstance(2026, 6, 15), Date.newInstance(2026, 6, 16) }; fixed = part == 1 ? new List<String>{ 'unset', 'litDate' } : new List<String>{ 'fmlNull' }; }
        if (t == 'Tim') { rows = new List<Object>{ Datetime.newInstanceGmt(2026, 6, 15, 9, 59, 59), Datetime.newInstanceGmt(2026, 6, 15, 10, 0, 0), Datetime.newInstanceGmt(2026, 6, 15, 10, 0, 1) }; vals = new List<Object>{ Datetime.newInstanceGmt(2026, 6, 15, 10, 0, 0), Datetime.newInstanceGmt(2026, 6, 15, 12, 0, 0) }; fixed = part == 1 ? new List<String>{ 'unset', 'litTime' } : new List<String>{ 'fmlNull' }; }
        if (t == 'Pck') { rows = new List<Object>{ 'Gamma', 'Alpha', 'alphabet', 'Beta', 'Be%ta' }; vals = new List<Object>{ 'Al', 'al', 'Alpha', 'alpha', 'Beta', '%', 'ta', 'Be', 'lpha', 'alphabet', 'Zo', 'Ant', 'Zoo' }; fixed = part == 1 ? new List<String>{ 'unset', 'emptyVar', 'litAl', 'litalpha', 'litEmpty', 'emptyConst' } : new List<String>{ 'fmlNull', 'fmlEmpty' }; }
        if (t == 'Pcs') { rows = new List<Object>{ 'Gamma', 'Alpha', 'alphabet', 'Beta', 'Be%ta' }; vals = new List<Object>{ 'Al', 'al', 'Alpha', 'alpha', 'Beta', '%', 'ta', 'Be', 'lpha', 'alphabet', 'Zo', 'Ant', 'Zoo' }; fixed = part == 1 ? new List<String>{ 'unset', 'litAl' } : new List<String>{ 'fmlNull' }; }
        for (Object v : rows) add(t, v, show(v)); add(t, null, 'NULL'); store();
        List<String> o = new List<String>(); vals.add(null); String differ = '', other = part == 1 ? 'var' : 'fml', src = 'Ff' + t + ver + '__c';
        for (Object v : vals) { String a = one(src, op + 'rec', el, v), b = one(src, op + other, el, v); if (part == 1) o.add('rec ' + show(v) + ': ' + a); if (a != b) differ += ' ; ' + other + ' ' + show(v) + ': ' + b; }
        for (String k : fixed) o.add(k + ': ' + one(src, op + k, el, null));
        return String.join(o, ' ; ') + (differ == '' ? ' ; ' + other + ': as rec' : differ) + legend();
    }
    public static String extra(String set_x, String ver, List<String> modes, String el) {
        if (set_x == 'Txt') { add('Txt', 'xabc', show('xabc')); add('Txt', 'abc', show('abc')); add('Txt', 'ABC', show('ABC')); add('Txt', 'abcd', show('abcd')); add('Txt', 'a%c', show('a%c')); add('Txt', 'a_c', show('a_c')); add('Txt', 'a\\c', show('a\\c')); add('Txt', 'a\'c', show('a\'c')); add('Txt', ' abc', show(' abc')); add('Txt', '10', show('10')); add('Txt', '9', show('9')); add('Txt', '', show('')); }
        if (set_x == 'Num') { add('Num', -5, '-5'); add('Num', 0, '0'); add('Num', 5, '5'); add('Num', 5.5, '5.5'); add('Num', 10, '10'); }
        if (set_x == 'Days') { for (Integer i = 14; i < 17; i++) add('Dat', Date.newInstance(2026, 6, i), 'day ' + i); }
        if (set_x == 'Today') { for (Integer i = -1; i < 2; i++) add('Dat', System.today().addDays(i), 'today' + (i < 0 ? '' : '+') + i); }
        if (set_x == 'Now') { for (Integer i : new List<Integer>{ -48, -1, 1, 48 }) add('Tim', System.now().addHours(i), 'now' + (i < 0 ? '' : '+') + i + 'h'); }
        if (set_x == 'Zone') { for (Datetime d : new List<Datetime>{ Datetime.newInstanceGmt(2026, 6, 14, 23, 59, 59), Datetime.newInstanceGmt(2026, 6, 15, 0, 0, 0), Datetime.newInstanceGmt(2026, 6, 15, 0, 0, 1), Datetime.newInstanceGmt(2026, 6, 15, 6, 59, 59), Datetime.newInstanceGmt(2026, 6, 15, 7, 0, 0), Datetime.newInstanceGmt(2026, 6, 15, 7, 0, 1), Datetime.newInstanceGmt(2026, 6, 16, 0, 0, 0), Datetime.newInstanceGmt(2026, 6, 16, 6, 59, 59), Datetime.newInstanceGmt(2026, 6, 16, 7, 0, 0) }) add('Tim', d, d.formatGmt('dd/HH:mm:ss')); }
        add(set_x == 'Txt' || set_x == 'Num' ? set_x : set_x == 'Days' || set_x == 'Today' ? 'Dat' : 'Tim', null, 'NULL'); store();
        List<String> o = new List<String>(); for (String m : modes) o.add(m + ': ' + one('FfX' + ver + '__c', m, el, null)); return 'user zone ' + UserInfo.getTimeZone().getID() + ' ; ' + String.join(o, ' ; ') + legend();
    }
    // control: LIKE of a query on the same picklists
    public static String likes(String t) {
        for (String v : new List<String>{ 'Gamma', 'Alpha', 'alphabet', 'Beta', 'Be%ta' }) add(t, v, v); add(t, null, 'NULL'); store(); List<String> o = new List<String>();
        for (String p : new List<String>{ 'Al%', 'al%', '%lpha%', '%ta', 'Be%', 'Beta', 'Zo%', 'Ant', '%\\%%', '%' }) { Set<Id> ids = new Set<Id>(); for (SObject r : Database.query('SELECT Id FROM FfRow__c WHERE ' + t + '__c LIKE :p')) ids.add(r.Id); o.add('LIKE ' + p + ': ' + hits(ids)); }
        return String.join(o, ' ; ');
    }
    public static String stored() { add('Txt', 'xabc', show('xabc')); add('Txt', 'abc', show('abc')); add('Txt', 'ABC', show('ABC')); add('Txt', 'abcd', show('abcd')); add('Txt', 'a%c', show('a%c')); add('Txt', 'a_c', show('a_c')); add('Txt', 'a\\c', show('a\\c')); add('Txt', 'a\'c', show('a\'c')); add('Txt', ' abc', show(' abc')); add('Txt', '10', show('10')); add('Txt', '9', show('9')); add('Txt', '', show('')); store(); List<String> o = new List<String>(); for (FfRow__c r : [SELECT Name, Txt__c FROM FfRow__c ORDER BY Id]) o.add(r.Name + ' > ' + (r.Txt__c == null ? 'null' : '"' + r.Txt__c + '"')); return String.join(o, ' ; '); }
}
