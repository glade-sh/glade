@IsTest public class GxKit {
    static Map<String, GxRow__c> rows = new Map<String, GxRow__c>(); static Account a1; static Account a2;
    static void acc() { a1 = new Account(Name = 'a1'); a2 = new Account(Name = 'a2'); insert new List<Account>{ a1, a2 }; }
    static String fail(DmlException e) { return 'save ' + e.getDmlType(0) + ' {' + e.getDmlMessage(0) + '}'; }
    static String upd(String k, GxSrc__c s) { s.Name = 's'; s.Kind__c = k; try { insert s; } catch (DmlException e) { return fail(e); } return [SELECT Out__c FROM GxSrc__c WHERE Id = :s.Id].Out__c == 'hit' ? 'updated' : 'not updated'; }
    public static void i(String k) {
        acc(); List<String> o = new List<String>(); String f = k.split('_')[1]; String i = a1.Id;
        if (f == 'Look') for (String v : new List<String>{ i, i.left(15), i.left(5), 'nope', null }) { String n = v == i ? 'id18' : v == i.left(15) ? 'id15' : v == i.left(5) ? 'id5' : v; o.add('filled / ' + n + ': ' + upd(k, new GxSrc__c(Look__c = a1.Id, V__c = v))); o.add('empty / ' + n + ': ' + upd(k, new GxSrc__c(V__c = v))); }
        if (f == 'Id') for (String v : new List<String>{ GxSrc__c.SObjectType.getDescribe().getKeyPrefix(), 'nope', null }) o.add((v == 'nope' || v == null ? v : 'key prefix') + ': ' + upd(k, new GxSrc__c(V__c = v)));
        if (f == 'Mul') for (String v : new List<String>{ 'a', 'a;b', 'b', 'B', 'c', null }) { o.add('a;b / ' + v + ': ' + upd(k, new GxSrc__c(Mul__c = 'a;b', V__c = v))); if (v == 'a' || v == null) o.add('empty / ' + v + ': ' + upd(k, new GxSrc__c(V__c = v))); }
        if (f == 'Box') for (Boolean b : new List<Boolean>{ true, false }) o.add('box ' + b + ': ' + upd(k, new GxSrc__c(Box__c = b))); System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
    static String one(GxSrc__c s) { GxAct.rows = null; GxAct.txt = null; try { insert s; } catch (DmlException e) { return fail(e); }
        Set<Id> h = new Set<Id>(); if (s.El__c == 'get') { if (GxAct.rows == null) return 'no flow'; for (GxRow__c r : GxAct.rows) h.add(r.Id); } else { if (GxAct.txt == null) return 'no flow'; for (GxRow__c r : rows.values()) h.add(r.Id); for (GxRow__c r : [SELECT Id FROM GxRow__c]) h.remove(r.Id); }
        List<String> o = new List<String>(); for (String n : rows.keySet()) if (h.contains(rows.get(n).Id)) o.add(n); return o.isEmpty() ? '-' : String.join(o, ' '); }
    static void pct() { rows.put('p5', new GxRow__c(Name = 'p5', Pct__c = 5)); rows.put('p7', new GxRow__c(Name = 'p7', Pct__c = 7)); rows.put('pEmpty', new GxRow__c(Name = 'pEmpty')); insert rows.values(); }
    public static void k(String k) { pct(); System.assert(false, 'OBS ' + one(new GxSrc__c(Name = 's', Kind__c = k, El__c = 'get', Pct__c = 5))); }
    public static void kSoql() { pct(); List<String> o = new List<String>(); for (GxRow__c r : [SELECT Name, Pct__c, Pf__c, Pg__c FROM GxRow__c ORDER BY Name]) o.add(r.Name + ' Pct ' + r.Pct__c + ' Pf ' + r.Pf__c + ' Pg ' + r.Pg__c); GxRow__c m = new GxRow__c(Pct__c = 5); Formula.recalculateFormulas(new List<GxRow__c>{ m }); o.add('recalculateFormulas Pf ' + m.Pf__c + ' Pg ' + m.Pg__c);
        for (String c : new List<String>{ 'Pf__c = 5', 'Pf__c = 0.05', 'Pf__c > 1', 'Pg__c = 5', 'Pg__c = 0.05', 'Pct__c = 5' }) o.add('WHERE ' + c + ': ' + Database.countQuery('SELECT COUNT() FROM GxRow__c WHERE ' + c)); System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    public static void kWrite() { GxSrc__c s = new GxSrc__c(Name = 's', Kind__c = 'K_write', Pct__c = 5); insert s; s = [SELECT Out__c, OutN__c, OutP__c FROM GxSrc__c WHERE Id = :s.Id]; System.assert(false, 'OBS Pf into text ' + s.Out__c + ' ; Pf into number ' + s.OutN__c + ' ; Pf into percent ' + s.OutP__c); }
    public static void j(String k, String el) { acc(); String f = k.split('_')[1], e = k.split('_')[3]; rows.put('r1', new GxRow__c(Name = 'r1', Txt__c = 'abc', Look__c = a1.Id)); rows.put('r2', new GxRow__c(Name = 'r2', Txt__c = 'x', Look__c = a2.Id)); rows.put('r3', new GxRow__c(Name = 'r3')); insert rows.values();
        System.assert(false, 'OBS ' + one(new GxSrc__c(Name = 's', Kind__c = k, El__c = el, V__c = f == 'Look' ? String.valueOf(a1.Id) : e == 'case' ? 'ABC' : 'abc', V2__c = f == 'Look' ? String.valueOf(a2.Id) : 'x'))); }
}
