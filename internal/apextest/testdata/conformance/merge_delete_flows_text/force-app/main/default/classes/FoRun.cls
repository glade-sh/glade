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

    static SObject make(String obj, String tag, String mode, String stop) { SObject o = (SObject) Type.forName(obj).newInstance(); o.put(obj == 'Account' ? 'Name' : 'LastName', tag); if (obj == 'Lead') o.put('Company', 'Co ' + tag); o.put('FoMode__c', mode); o.put('FoStop__c', stop == '-' ? null : stop); return o; }
    static String left(String obj) { List<String> l = new List<String>(); String f = obj == 'Account' ? 'Name' : 'LastName'; for (SObject o : Database.query('SELECT ' + f + ', IsDeleted, MasterRecordId FROM ' + obj + ' ORDER BY ' + f + ' ALL ROWS')) l.add(o.get(f) + ((Boolean) o.get('IsDeleted') ? ' deleted' : ' kept') + (o.get('MasterRecordId') == null ? '' : ' master')); return ' | left[' + String.join(l, ', ') + ']' + FoState.see() + logs(); }
    static void refs(String obj, List<SObject> l) { List<FoRef__c> r = new List<FoRef__c>(); for (SObject o : l) { FoRef__c x = new FoRef__c(Name = 'c' + FoState.tag(o)); x.put(obj + '__c', o.Id); r.add(x); } insert r; }
    public static String fuse(String obj, String mode, String masterStop, String stops, String route) {
        SObject m = make(obj, 'Mast', mode, masterStop); insert m; List<SObject> l = (List<SObject>) Type.forName('List<' + obj + '>').newInstance(); List<String> tags = new List<String>{ 'Xeno', 'Yurt' }, st = stops.split(','); for (Integer i = 0; i < st.size(); i++) l.add(make(obj, tags[i], mode, st[i])); insert l; refs(obj, l); FoState.master = m.Id;
        String res = '', use = ''; FoState.look = true; mark();
        try { if (route == 'statement') { if (obj == 'Account') { Account a = (Account) m; List<Account> b = (List<Account>) l; Account c = b[0]; if (b.size() == 1) merge a c; else merge a b; } else if (obj == 'Contact') { Contact a = (Contact) m; List<Contact> b = (List<Contact>) l; Contact c = b[0]; if (b.size() == 1) merge a c; else merge a b; } else { Lead a = (Lead) m; List<Lead> b = (List<Lead>) l; Lead c = b[0]; if (b.size() == 1) merge a c; else merge a b; } use = used(); res = 'ok'; }
            else { List<Database.MergeResult> rs = obj == 'Account' ? Database.merge((Account) m, (List<Account>) l, false) : obj == 'Contact' ? Database.merge((Contact) m, (List<Contact>) l, false) : Database.merge((Lead) m, (List<Lead>) l, false); use = used(); for (Database.MergeResult x : rs) { if (x.isSuccess()) res += 'ok merged ' + x.getMergedRecordIds().size() + ' refs ' + x.getUpdatedRelatedIds().size() + ' ; '; else for (Database.Error e : x.getErrors()) res += '!' + err(e) + ' ; '; } } }
        catch (DmlException e) { use = used(); res = caught(e); } catch (Exception e) { use = used(); res = e.getTypeName() + ' ' + e.getMessage(); }
        FoState.look = false; return '[' + res + ']' + use + ' order ' + String.join(FoState.log, ', ') + left(obj);
    }
    public static String cascade(String mode, String stops, Boolean atomic) {
        List<SObject> a = new List<Account>(); List<String> st = stops.split(','); for (Integer i = 0; i < st.size(); i++) a.add(make('Account', 'Acc' + i, mode, '-')); insert a; List<Contact> c = new List<Contact>(); for (Integer i = 0; i < st.size(); i++) { Contact x = (Contact) make('Contact', 'Con' + i, mode, st[i]); x.AccountId = a[i].Id; c.add(x); } insert c; FoState.look = true;
        String o = wipe(a, atomic); FoState.look = false; return o + left('Account') + left('Contact');
    }


    public static String plain(String obj, String mode, String stops, Boolean atomic, String refuse) {
        List<SObject> l = (List<SObject>) Type.forName('List<' + obj + '>').newInstance(); List<String> st = stops.split(','); for (Integer i = 0; i < st.size(); i++) l.add(make(obj, new List<String>{ 'Xeno', 'Yurt', 'Zulu' }[i], mode, st[i])); insert l;
        FoState.refuse = refuse; FoState.look = true; String o = wipe(l, atomic); FoState.look = false; return o + left(obj);
    }
    public static String fuseLog(String obj, String stops, String route, String refuse) { FoState.refuse = refuse; return fuse(obj, 'log', '-', stops, route); }
}
