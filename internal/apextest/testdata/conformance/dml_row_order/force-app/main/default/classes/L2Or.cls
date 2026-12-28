public class L2Or {
    public static Boolean off = true;
    // Rows 1 and 3 get an error in the before (e) or after (a) triggers, or row 3 throws (t).
    public static String mode = '';
    static Map<Id, String> names = new Map<Id, String>();
    static List<String> events = new List<String>();
    static List<String> out = new List<String>();
    static String show(List<String> s) { return s.size() > 8 ? String.join(new List<String>{s[0], s[1], s[2], '..' + s.size() + '..', s[s.size() - 2], s[s.size() - 1]}, ' ') : String.join(s, ' '); }
    static String show(List<SObject> l) { List<String> s = new List<String>(); for (SObject r : l) s.add(r.Id == null ? (String) r.get('Name') : names.get(r.Id)); return show(s); }
    public static void run(String kind, Boolean isBefore, String how, List<SObject> old, List<SObject> now, Map<Id, SObject> oldMap, Map<Id, SObject> newMap) {
        if (off) return;
        List<SObject> l = how == 'D' ? old : now; String s = show(l);
        if (how == 'U' && show(old) != s) s += ' old ' + show(old);
        if (how == 'U' && show(oldMap.values()) != s) s += ' oldMap ' + show(oldMap.values());
        Map<Id, SObject> m = how == 'D' ? oldMap : newMap;
        if (m != null && show(m.values()) != s) s += ' map ' + show(m.values());
        if (m != null) { List<String> k = new List<String>(); for (Id i : m.keySet()) k.add(names.get(i)); if (show(k) != s) s += ' keys ' + show(k); }
        events.add(kind + (isBefore ? 'B' : 'A') + how + '[' + s + ']');
        for (SObject r : l) {
            String n = names.get(r.Id);
            if (n != '1' && n != '3') continue;
            if (mode == (isBefore ? 'e' : 'a') || mode == 'n' && !isBefore) r.addError('no' + n);
            if (mode == 't' && n == '3' && isBefore) throw new IllegalArgumentException('thrown');
        }
    }
    static List<SObject> make(String o, Integer n, String field, SObject like_x, String prefix) {
        List<SObject> l = (List<SObject>) Type.forName('List<' + o + '>').newInstance();
        for (Integer i = 0; i < n; i++) { SObject r = like_x.clone(false, true, false, false); r.put(field, prefix + i); l.add(r); }
        insert l;
        for (Integer i = 0; i < n; i++) names.put(l[i].Id, prefix + i);
        return l;
    }
    // Lists of one object type instead of List<SObject>.
    public static Boolean typed = false;
    static List<SObject> pick(List<SObject> l, List<Integer> at) { List<SObject> x = typed && !at.isEmpty() ? (List<SObject>) Type.forName('List<' + l[0].getSObjectType() + '>').newInstance() : new List<SObject>(); for (Integer i : at) x.add(l[i].getSObjectType().newSObject(l[i].Id)); return x; }
    static List<Integer> mixed(Integer n) { List<Integer> l = new List<Integer>(); for (Integer i = 0; i < n; i++) l.add(Math.mod(i * 7 + 3, n)); return l; }
    static List<Integer> turned(Integer n) { List<Integer> l = new List<Integer>(); for (Integer i = n - 1; i >= 0; i--) l.add(i); return l; }
    static String clean(String s) { return s.replaceAll('[a-zA-Z0-9]{15,18}', '<id>').replaceAll('\\s+', ' ').left(230); }
    static String results(List<SObject> l, List<Object> rs) {
        List<String> s = new List<String>();
        for (Integer i = 0; i < rs.size(); i++) {
            Boolean ok; Id id; List<Database.Error> e;
            if (rs[i] instanceof Database.SaveResult) { Database.SaveResult r = (Database.SaveResult) rs[i]; ok = r.isSuccess(); id = r.getId(); e = r.getErrors(); }
            else if (rs[i] instanceof Database.DeleteResult) { Database.DeleteResult r = (Database.DeleteResult) rs[i]; ok = r.isSuccess(); id = r.getId(); e = r.getErrors(); }
            else { Database.UndeleteResult r = (Database.UndeleteResult) rs[i]; ok = r.isSuccess(); id = r.getId(); e = r.getErrors(); }
            s.add((id == null ? '-' : names.get(id)) + (ok ? '' : ' ' + e[0].getStatusCode() + ' ' + clean(e[0].getMessage()).left(30)));
        }
        return ' = ' + show(s);
    }
    static void step(String name, String how, List<SObject> l, Boolean all) {
        events.clear(); off = false; String r = '';
        try {
            if (how == 'update') { if (all) update l; else r = results(l, Database.update(l, false)); }
            if (how == 'delete') { if (all) delete l; else r = results(l, Database.delete(l, false)); }
            if (how == 'undelete') { if (all) undelete l; else r = results(l, Database.undelete(l, false)); }
        } catch (ListException e) { r = ' ! ' + clean(e.getMessage()); } catch (DmlException e) {
            List<String> s = new List<String>(); for (Integer i = 0; i < e.getNumDml(); i++) s.add(e.getDmlIndex(i) + ':' + names.get(e.getDmlId(i)) + ' ' + e.getDmlType(i) + ' ' + clean(e.getDmlMessage(i)).left(30));
            r = ' ! ' + String.join(s, ' & ') + ' | ' + clean(e.getMessage());
        }
        off = true;
        out.add(name + ' ' + how + (all ? '' : ' part') + ': ' + String.join(events, ' ') + r);
    }
    static void all(String name, List<SObject> l, List<Integer> at, Boolean back) {
        step(name, 'update', pick(l, at), true); step(name, 'update', pick(l, at), false);
        step(name, 'delete', pick(l, at), true); if (back) step(name, 'undelete', pick(l, at), true);
        if (back) { step(name, 'delete', pick(l, at), false); step(name, 'undelete', pick(l, at), false); }
    }
    static void done() { System.assert(false, '\n' + String.join(out, '\n')); }
    public static void grant() { User me = new User(Id = UserInfo.getUserId()); System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Or'].Id); } }
    static Boolean back(String o) { return o != 'x'; }
    static SObject sample(String o) {
        if (o == 'Contact') return new Contact();
        if (o == 'Opportunity') return new Opportunity(StageName = 'Prospecting', CloseDate = Date.today());
        if (o == 'Case') return new Case();
        if (o == 'Lead') return new Lead(Company = 'c');
        if (o == 'Task') return new Task();
        if (o == 'Event') return new Event(DurationInMinutes = 5, ActivityDateTime = System.now());
        return o == 'Account' ? (SObject) new Account() : new L2OrP__c();
    }
    static String nameOf(String o) { return o == 'Contact' || o == 'Lead' ? 'LastName' : o == 'Case' || o == 'Task' || o == 'Event' ? 'Subject' : 'Name'; }
    public static void plain(String o, Integer n) {
        List<SObject> l = make(o, n, nameOf(o), sample(o), '');
        all('mixed', l, mixed(n), true); if (n < 9) all('turned', l, turned(n), true);
        done();
    }
    // Refusals: which row the exception names first, and what the results say.
    public static void refuse(String m) {
        List<SObject> l = make('L2OrP__c', 5, 'Name', new L2OrP__c(), '');
        List<List<Integer>> ways = new List<List<Integer>>{new List<Integer>{0, 1, 2, 3, 4}, mixed(5), turned(5)};
        for (List<Integer> at : ways) for (Boolean b : new List<Boolean>{true, false}) {
            mode = m;
            List<SObject> x = pick(l, at);
            for (SObject r : x) { String n = names.get(r.Id); if (n == '1' || n == '3') { if (m == 'v') r.put('Mode__c', 'v'); if (m == 'l') r.put('Note__c', 'x'.repeat(30)); } }
            step(m, 'update', x, b);
            if (m == 'v' || m == 'l') continue;
            System.Savepoint sp = Database.setSavepoint(); step(m, 'delete', pick(l, at), b); Database.rollback(sp);
            mode = ''; delete pick(l, at); mode = m == 'a' ? 'n' : '';
            step(m, 'undelete', pick(l, at), b); mode = ''; List<L2OrP__c> gone = [SELECT Id FROM L2OrP__c WHERE IsDeleted = true ALL ROWS]; if (!gone.isEmpty()) undelete gone;
        }
        done();
    }
    // More than 200 rows of which rows 1 and 3 are refused, and Ids out of order.
    public static void many(Integer n) {
        List<SObject> l = make('L2OrP__c', n, 'Name', new L2OrP__c(), '');
        for (Boolean b : new List<Boolean>{true, false}) for (String m : new List<String>{'e', 'a'}) { mode = m; System.Savepoint sp = Database.setSavepoint(); step(m, 'delete', pick(l, turned(n)), b); Database.rollback(sp); mode = ''; }
        List<Id> ids = new List<Id>(); for (Integer i : mixed(n)) ids.add(l[i].Id);
        events.clear(); off = false; Database.delete(ids); off = true; out.add('ids delete: ' + String.join(events, ' '));
        events.clear(); off = false; Database.undelete(ids); off = true; out.add('ids undelete: ' + String.join(events, ' '));
        done();
    }
    // Rows without an Id, the same row twice, a row that is gone.
    public static void odd() {
        List<SObject> l = make('L2OrP__c', 5, 'Name', new L2OrP__c(), '');
        for (Boolean b : new List<Boolean>{true, false}) {
            List<SObject> x = pick(l, new List<Integer>{3, 1, 0}); x.add(1, new L2OrP__c(Name = 'none')); step('noId', 'update', x, b);
            step('twice', 'update', pick(l, new List<Integer>{3, 1, 3, 0}), b);
        }
        delete pick(l, new List<Integer>{2});
        for (Boolean b : new List<Boolean>{false, true}) { step('gone', 'update', pick(l, new List<Integer>{3, 2, 0}), b); step('gone', 'delete', pick(l, new List<Integer>{3, 2, 0}), b); }
        done();
    }
    // Lists of two object types.
    public static void types() {
        List<SObject> p = make('L2OrP__c', 4, 'Name', new L2OrP__c(), 'p');
        List<SObject> a = make('Account', 4, 'Name', new Account(), 'a');
        for (Boolean b : new List<Boolean>{true, false}) for (String how : new List<String>{'update', 'delete', 'undelete'}) {
            List<SObject> x = new List<SObject>(); x.addAll(pick(p, new List<Integer>{3, 1})); x.addAll(pick(a, new List<Integer>{2, 0, 1})); x.addAll(pick(p, new List<Integer>{2, 0}));
            step('types', how, x, b);
            if (how != 'update') continue;
            x = new List<SObject>{pick(p, new List<Integer>{3})[0], pick(a, new List<Integer>{2})[0], pick(p, new List<Integer>{1})[0], pick(a, new List<Integer>{0})[0]}; step('turns', how, x, b);
        }
        done();
    }
    // The children of deleted parents.
    public static void cascade(String kinds, List<Integer> at) {
        List<SObject> p = make('L2OrP__c', 3, 'Name', new L2OrP__c(), 'p');
        for (String kind : kinds.split('')) {
            List<SObject> l = (List<SObject>) Type.forName('List<L2Or' + kind + '__c>').newInstance();
            for (Integer i = 0; i < 6; i++) { SObject r = Type.forName('L2Or' + kind + '__c') == L2OrC__c.class ? (SObject) new L2OrC__c() : (SObject) new L2OrK__c(); r.put('Name', '' + i); r.put('P__c', p[Math.mod(i * 2 + 1, 3)].Id); l.add(r); }
            insert l;
            for (Integer i = 0; i < 6; i++) names.put(l[i].Id, kind.toLowerCase() + i + 'p' + Math.mod(i * 2 + 1, 3));
        }
        for (Boolean b : new List<Boolean>{true, false}) { step('cascade', 'delete', pick(p, at), b); step('cascade', 'undelete', pick(p, at), b); }
        mode = 'e'; done();
    }
    // Ids, a map and a query in place of a list.
    public static void forms() {
        List<SObject> l = make('L2OrP__c', 5, 'Name', new L2OrP__c(), '');
        List<L2OrP__c> q = [SELECT Id, Name FROM L2OrP__c ORDER BY Name DESC];
        step('query', 'update', q, true);
        Map<Id, L2OrP__c> m = new Map<Id, L2OrP__c>(); for (Integer i : mixed(5)) m.put(l[i].Id, new L2OrP__c(Id = l[i].Id));
        step('map', 'update', m.values(), true);
        List<Id> ids = new List<Id>(); for (Integer i : mixed(5)) ids.add(l[i].Id);
        events.clear(); off = false; Database.delete(ids); off = true; out.add('ids delete: ' + String.join(events, ' '));
        events.clear(); off = false; Database.undelete(ids); off = true; out.add('ids undelete: ' + String.join(events, ' '));
        List<L2OrP__c> u = new List<L2OrP__c>{new L2OrP__c(Name = 'new'), new L2OrP__c(Id = l[4].Id), new L2OrP__c(Id = l[2].Id)};
        events.clear(); off = false; upsert u; off = true; out.add('upsert: ' + String.join(events, ' '));
        done();
    }
}
