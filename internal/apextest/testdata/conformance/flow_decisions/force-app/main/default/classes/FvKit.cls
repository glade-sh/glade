@IsTest public class FvKit {
    static FvSrc__c v(String n, Decimal x, Decimal p, Date d, Datetime a, Boolean b, String k, String t) { return new FvSrc__c(Name = n, N__c = x, Cur__c = x, Pct__c = p, Day__c = d, At__c = a, Box__c = b, Pick__c = k, T__c = t); }
    static FvSrc__c c(String n, String t, String t2, Decimal x, Decimal x2, Integer d, Integer d2, String k) { return new FvSrc__c(Name = n, T__c = t, T2__c = t2, N__c = x, N2__c = x2, Day__c = d == null ? null : Date.newInstance(2026, 1, d), Day2__c = d2 == null ? null : Date.newInstance(2026, 1, d2), Pick__c = k); }
    static List<FvSrc__c> rows(String s) {
        Date d = Date.newInstance(2026, 12, 31); Datetime a = Datetime.newInstanceGmt(2026, 7, 1, 20, 5, 0);
        if (s == 'val') return new List<FvSrc__c>{ v('v1', 1234.5, 12.5, Date.newInstance(2026, 1, 5), Datetime.newInstanceGmt(2026, 1, 5, 2, 30, 0), true, 'a', 'abc'), v('v2', 7, 7, d, a, false, 'b', 'x'), v('v3', 0, 0, d, a, false, 'b', 'x'), v('v4', -1234567.89, -0.5, d, a, false, 'b', 'x'), new FvSrc__c(Name = 'v5') };
        if (s == 'cmp') return new List<FvSrc__c>{ c('c1', 'abc', 'abc', 5, 5, 5, 5, 'a'), c('c2', 'abc', 'ABC', 5, 4, 5, 4, 'b'), c('c3', 'abc', 'x', 4, 5, 4, 5, null), c('c4', null, null, null, null, null, null, null), c('c5', 'abc', null, 5, null, 5, null, 'a') };
        List<FvSrc__c> l = new List<FvSrc__c>(); for (Integer i = 0; i < 8; i++) l.add(new FvSrc__c(Name = (i / 4) + '' + Math.mod(i / 2, 2) + Math.mod(i, 2), Box__c = i / 4 == 1, Box2__c = Math.mod(i / 2, 2) == 1, Box3__c = Math.mod(i, 2) == 1)); return l;
    }
    static String show(SObject s) { List<String> o = new List<String>(); for (String f : new List<String>{ 'OutPath__c', 'OutT__c', 'OutN__c', 'OutCur__c', 'OutDay__c', 'OutAt__c', 'OutBox__c', 'OutPick__c' }) { Object x = s.get(f); if (x == null || (x == false && !box)) continue; o.add(f.removeStart('Out').removeEnd('__c') + ' ' + (x instanceof String ? '"' + x + '"' : x instanceof Datetime && f == 'OutAt__c' ? ((Datetime) x).formatGmt('yyyy-MM-dd HH:mm') + 'Z' : x instanceof Date ? String.valueOf(x) : String.valueOf(x))); } return o.isEmpty() ? 'nothing' : String.join(o, ', '); }
    static Boolean box = false;
    public static void go(String route, String k, String s, Boolean b) {
        box = b; insert new List<FvLook__c>{ new FvLook__c(Name = 'zero', N__c = 0, Day__c = Date.newInstance(2026, 1, 5)), new FvLook__c(Name = 'one', N__c = 1, Day__c = Date.newInstance(2026, 1, 5)), new FvLook__c(Name = 'null') };
        List<FvSrc__c> l = rows(s); if (route != 'u') for (FvSrc__c r : l) r.Kind__c = route + '_' + k; Map<String, String> e = new Map<String, String>();
        List<Database.SaveResult> z = Database.insert(l, false); for (Integer i = 0; i < l.size(); i++) if (!z[i].isSuccess()) e.put(l[i].Name, 'REFUSED ' + z[i].getErrors()[0].getStatusCode() + ' ' + z[i].getErrors()[0].getMessage());
        l = [SELECT Name, T__c, T2__c, N__c, N2__c, Cur__c, Pct__c, Day__c, Day2__c, At__c, Box__c, Box2__c, Box3__c, Pick__c, NoN__c, NoDay__c, NoT__c, OutPath__c, OutT__c, OutN__c, OutCur__c, OutDay__c, OutAt__c, OutBox__c, OutPick__c FROM FvSrc__c ORDER BY CreatedDate, Name];
        if (route == 'u') for (FvSrc__c r : l) try { Flow.Interview.createInterview('Fu_' + k, new Map<String, Object>{ 'rec' => r }).start(); } catch (Exception x) { e.put(r.Name, 'FAILED ' + x.getTypeName() + ' ' + x.getMessage()); }
        Map<String, SObject> m = new Map<String, SObject>(); if (route == 'b') for (FvSrc__c r : l) m.put(r.Name, r); else for (FvOut__c r : [SELECT Name, OutPath__c, OutT__c, OutN__c, OutCur__c, OutDay__c, OutAt__c, OutBox__c, OutPick__c FROM FvOut__c]) m.put(r.Name, r);
        List<String> o = new List<String>(); for (FvSrc__c r : rows(s)) o.add(r.Name + ': ' + (e.containsKey(r.Name) ? e.get(r.Name) : m.containsKey(r.Name) ? show(m.get(r.Name)) : 'no record')); System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
}
