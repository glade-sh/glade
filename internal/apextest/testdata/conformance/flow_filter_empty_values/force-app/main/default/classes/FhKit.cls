@IsTest public class FhKit {
    static Map<String, FhRow__c> rows = new Map<String, FhRow__c>();
    static void make() {
        Account a1 = new Account(Name = 'a1'), a2 = new Account(Name = 'a2'); insert new List<Account>{ a1, a2 };
        rows.put('r1', new FhRow__c(Name = 'r1', Box__c = true, Txt__c = 'abc', Mail__c = 'u@example.com', Pick__c = 'a', Num__c = 5, Time__c = Time.newInstance(10, 0, 0, 0), Look__c = a1.Id)); rows.put('r2', new FhRow__c(Name = 'r2', Txt__c = '0', Num__c = 0, Time__c = Time.newInstance(12, 0, 0, 0), Look__c = a2.Id)); rows.put('r3', new FhRow__c(Name = 'r3')); insert rows.values();
        insert new List<FhKid__c>{ new FhKid__c(Name = 'k1', Par__c = rows.get('r1').Id, Amount__c = 5), new FhKid__c(Name = 'k2', Par__c = rows.get('r1').Id, Amount__c = 5), new FhKid__c(Name = 'k3', Par__c = rows.get('r3').Id) };
    }
    static String names(Set<Id> s) { List<String> o = new List<String>(); for (String n : rows.keySet()) if (s.contains(rows.get(n).Id)) o.add(n); return o.isEmpty() ? '-' : String.join(o, ' '); }
    static String one(FhSrc__c s) { FhAct.rows = null; FhAct.txt = null; try { insert s; } catch (DmlException e) { return 'save ' + e.getDmlType(0) + ' {' + e.getDmlMessage(0) + '}'; }
        Set<Id> h = new Set<Id>(); if (s.El__c == 'get') { if (FhAct.rows == null) return 'no flow'; for (FhRow__c r : FhAct.rows) h.add(r.Id); return names(h); }
        if (FhAct.txt == null) return 'no flow'; for (FhRow__c r : rows.values()) h.add(r.Id); for (FhRow__c r : [SELECT Id FROM FhRow__c]) h.remove(r.Id); String x = names(h); if (!h.isEmpty()) Database.undelete(new List<Id>(h)); return x; }
    public static void go(String k, String el) {
        make(); List<String> o = new List<String>();
        if (k.endsWith('_rec')) { o.add('10:00: ' + one(new FhSrc__c(Name = 's', Kind__c = k, El__c = el, Time__c = Time.newInstance(10, 0, 0, 0)))); o.add('empty: ' + one(new FhSrc__c(Name = 's', Kind__c = k, El__c = el))); }
        else o.add(one(new FhSrc__c(Name = 's', Kind__c = k, El__c = el, V__c = k.endsWith('_v') ? [SELECT Auto__c FROM FhRow__c WHERE Name = 'r1'].Auto__c : null))); System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
    public static void h(String k) { List<String> o = new List<String>(); for (Boolean b : new List<Boolean>{ true, false }) { FhSrc__c s = new FhSrc__c(Name = 's', Kind__c = k, Box__c = b); String e = 'saved'; try { insert s; } catch (DmlException x) { e = 'save ' + x.getDmlType(0) + ' {' + x.getDmlMessage(0) + '}'; } List<FhSrc__c> g = [SELECT Out__c FROM FhSrc__c WHERE Id = :s.Id]; o.add('box ' + b + ': ' + e + ', ' + (g.isEmpty() ? 'no record' : g[0].Out__c == null ? 'not updated' : 'updated')); } System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    public static void stored() { make(); List<String> o = new List<String>(); for (FhRow__c r : [SELECT Name, Cnt__c, Sum__c, Time__c, Box__c FROM FhRow__c ORDER BY Name]) o.add(r.Name + ' count ' + r.Cnt__c + ' sum ' + r.Sum__c + ' time ' + r.Time__c + ' box ' + r.Box__c); System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
}
