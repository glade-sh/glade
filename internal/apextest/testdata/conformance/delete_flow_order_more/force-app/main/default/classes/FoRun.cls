public class FoRun {
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }
    static Integer q0; static Integer s0; static Integer r0; static Integer y0;
    static void mark() { FoState.log.clear(); FoState.runs.clear(); q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); y0 = Limits.getQueryRows(); }
    static String used() { return ' used queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0) + ' queryRows=' + (Limits.getQueryRows() - y0) + ' (before ' + q0 + '/' + s0 + '/' + r0 + ' after ' + Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows() + ')'; }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String many(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' | '); }
    static String logs() { List<String> l = new List<String>(); for (FoLog__c g : [SELECT Name FROM FoLog__c ORDER BY Id]) l.add(g.Name); return ' logs[' + (l.size() > 12 ? FoState.few(l) : String.join(l, ', ')) + ']'; }
    static String caught(DmlException e) { List<String> x = new List<String>(); for (Integer i = 0; i < e.getNumDml(); i++) x.add('index ' + e.getDmlIndex(i) + ' ' + e.getDmlType(i).name() + ' ' + e.getDmlMessage(i) + ' ' + e.getDmlFieldNames(i)); return 'caught ' + e.getNumDml() + ' ' + String.join(x, ' | '); }
    static String wipe(List<SObject> l, Boolean atomic) {
        List<String> res = new List<String>(); Map<String, Integer> sum = new Map<String, Integer>(); String use = '';
        mark(); try { List<Database.DeleteResult> rs = Database.delete(l, atomic); use = used(); for (Integer i = 0; i < l.size(); i++) { String r = ''; if (rs[i].isSuccess()) r = 'ok'; else for (Database.Error e : rs[i].getErrors()) r += '!' + err(e); res.add(FoState.tag(l[i]) + ' ' + r); put(sum, r); } }
        catch (DmlException e) { use = used(); String c = caught(e); res.add(c); put(sum, c); }
        return '[' + (l.size() > 6 ? many(sum) : String.join(res, ' | ')) + ']' + use + ' order ' + String.join(FoState.log, ', ');
    }

    public static String src(String mode, String stops, Boolean atomic, String how) {
        List<FoSrc__c> l = new List<FoSrc__c>(); List<String> st = stops.split(','); for (Integer i = 0; i < st.size(); i++) l.add(new FoSrc__c(Name = 'ABCDEFG'.substring(i, i + 1), Mode__c = mode, Stop__c = st[i] == '-' ? null : st[i], Note__c = mode.startsWith('self') ? 'old' : null));
        insert l; FoState.look = how == 'look'; FoState.lim = how == 'lim'; FoState.write = how == 'write'; if (mode.startsWith('self')) FoState.extra = 'self';
        String o = wipe(l, atomic); FoState.look = false; FoState.write = false; List<String> left = new List<String>(); for (FoSrc__c s : [SELECT Name, Note__c, IsDeleted FROM FoSrc__c ORDER BY Name ALL ROWS]) left.add(s.Name + (s.IsDeleted ? ' deleted' : ' kept') + (s.Note__c == null ? '' : ' note ' + s.Note__c)); return o + ' | left[' + String.join(left, ', ') + ']' + logs();
    }
    public static String big(String mode, Integer n, Integer at, String stop, Boolean atomic, String how) {
        List<FoSrc__c> l = new List<FoSrc__c>(); for (Integer i = 0; i < n; i++) l.add(new FoSrc__c(Name = 'r' + String.valueOf(1000 + i).substring(1), Mode__c = mode, Stop__c = i == at ? stop : null)); insert l; FoState.lim = how == 'lim';
        String o = wipe(l, atomic); return o + ' | left ' + [SELECT COUNT() FROM FoSrc__c] + logs();
    }
    static String kids() { List<String> l = new List<String>(); for (FoKid__c k : [SELECT Name, Amt__c FROM FoKid__c ORDER BY Name]) l.add(k.Name + ' ' + k.Amt__c); for (FoPar__c p : [SELECT Name, Total__c, Cnt__c FROM FoPar__c ORDER BY Name]) l.add(p.Name + ' total ' + p.Total__c + ' of ' + p.Cnt__c); return ' | left[' + String.join(l, ', ') + ']' + logs(); }
    public static String sum(String mode, String stops, Boolean atomic) {
        FoPar__c p = new FoPar__c(Name = 'P'); insert p; List<FoKid__c> l = new List<FoKid__c>(); List<String> st = stops.split(','); Integer v = 1; for (Integer i = 0; i < st.size(); i++) { l.add(new FoKid__c(Name = 'ABCDEFG'.substring(i, i + 1), Par__c = p.Id, Amt__c = v, Mode__c = mode, Stop__c = st[i] == '-' ? null : st[i])); v = v * 2; } insert l;
        List<FoKid__c> x = new List<FoKid__c>{ new FoKid__c(Name = 'S', Ref__c = 'sib', Par__c = p.Id, Amt__c = 8) }; if (mode == 'own') { x.clear(); for (FoKid__c k : l) x.add(new FoKid__c(Name = 'S' + k.Name, Ref__c = k.Name, Par__c = p.Id, Amt__c = 10)); } insert x;
        return wipe(l, atomic) + kids();
    }
    public static String cascade(String parentMode, String kidMode, String parentStops, String kidStops, Boolean atomic, String how) {
        List<FoPar__c> l = new List<FoPar__c>(); List<String> ps = parentStops.split(','); List<String> ks = kidStops.split(','); for (Integer i = 0; i < ps.size(); i++) l.add(new FoPar__c(Name = 'P' + i, Mode__c = parentMode, Stop__c = ps[i] == '-' ? null : ps[i])); insert l;
        List<FoKid__c> k = new List<FoKid__c>(); for (Integer i = 0; i < ps.size(); i++) k.add(new FoKid__c(Name = 'k' + i, Par__c = l[i].Id, Amt__c = i + 1, Mode__c = kidMode, Stop__c = ks[i] == '-' ? null : ks[i])); insert k; FoState.look = how == 'look';
        String o = wipe(l, atomic); FoState.look = false; return o + kids();
    }


    public static String lookups(String obj, String mode, String stops, Boolean atomic) {
        List<FoPar__c> l = new List<FoPar__c>(); List<String> st = stops.split(','); for (Integer i = 0; i < st.size(); i++) l.add(new FoPar__c(Name = 'P' + i)); insert l;
        List<FoKid__c> k = new List<FoKid__c>(); if (obj == 'FoGra__c') { for (FoPar__c p : l) k.add(new FoKid__c(Name = 'k' + p.Name, Par__c = p.Id, Amt__c = 1)); insert k; }
        List<SObject> x = (List<SObject>) Type.forName('List<' + obj + '>').newInstance(); for (Integer i = 0; i < st.size(); i++) { SObject o = (SObject) Type.forName(obj).newInstance(); o.put('Name', 'x' + i); o.put('Mode__c', mode); o.put('Stop__c', st[i] == '-' ? null : st[i]); if (obj == 'FoGra__c') o.put('Kid__c', k[i].Id); else o.put('Par__c', l[i].Id); x.add(o); } insert x;
        FoState.look = true; String o = obj == 'FoGra__c' && mode == 'act' ? wipe(k, atomic) : wipe(l, atomic); FoState.look = false; List<String> left = new List<String>(); for (SObject s : Database.query('SELECT Name FROM ' + obj + ' ORDER BY Name')) left.add((String) s.get('Name')); return o + ' | details left[' + String.join(left, ', ') + ']' + kids();
    }
}
