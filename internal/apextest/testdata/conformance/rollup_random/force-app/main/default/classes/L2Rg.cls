public class L2Rg {
    static final Map<String, List<String>> SUMS = new Map<String, List<String>>{'A' => new List<String>{'RS', 'RC', 'RX', 'RN', 'FS', 'FC', 'QS', 'QX', 'SS'}, 'B' => new List<String>{'RS', 'RC', 'RX', 'QS'}, 'T' => new List<String>{'Tot'}};
    static final Map<String, String> READ = new Map<String, String>{'A' => 'SELECT Name, RS__c, RC__c, RX__c, RN__c, FS__c, FC__c, QS__c, QX__c, SS__c, Tw__c, Up__c FROM L2RgA__c', 'B' => 'SELECT Name, RS__c, RC__c, RX__c, QS__c, Tw__c FROM L2RgB__c', 'T' => 'SELECT Name, Tot__c, Tw__c FROM L2RgT__c'};
    static List<String> events = new List<String>();
    static Boolean off = true;
    static Map<String, SObject> parents = new Map<String, SObject>();
    static Map<String, Id> ids = new Map<String, Id>();
    // Nested statements still to run, each "<trigger run>:<way>:<statement>".
    static List<String> plan = new List<String>();
    static String show(Object v) { return v == null ? '-' : '' + v; }
    static String num(SObject r, String f) { return show(r.get(f + '__c')); }
    // One line for each update trigger of a parent: the roll-ups that change, then
    // what a query or a formula reads if it is not the value of that moment.
    public static void parent(String kind, Boolean isBefore, List<SObject> old, List<SObject> now) {
        if (off) return;
        Set<Id> some = new Map<Id, SObject>(now).keySet();
        Map<Id, SObject> stored = new Map<Id, SObject>(Database.query(READ.get(kind) + ' WHERE Id IN :some'));
        List<String> lines = new List<String>();
        for (Integer i = 0; i < now.size(); i++) {
            SObject a = old[i], b = now[i], c = stored.get(b.Id); String s = (String) b.get('Name');
            for (String f : SUMS.get(kind)) {
                if (num(a, f) != num(b, f)) s += ' ' + f + num(a, f) + '>' + num(b, f);
                if (num(c, f) != num(isBefore ? a : b, f)) s += ' q' + f + num(c, f);
            }
            for (SObject r : new List<SObject>{a, b}) {
                String m = r === a ? 'old' : 'new', total = kind == 'T' ? 'Tot' : 'RS';
                Decimal v = (Decimal) r.get(total + '__c');
                if ((Decimal) r.get('Tw__c') != v * 2) s += ' ' + m + 'Tw' + num(r, 'Tw') + 'of' + show(v);
                if (kind == 'T') continue;
                if ((String) r.get('Tx__c') != 's' + v) s += ' ' + m + 'Tx' + num(r, 'Tx') + 'of' + show(v);
                Decimal x = (Decimal) r.get('RX__c');
                if ((Decimal) r.get('Mx__c') != (x == null ? -1 : x)) s += ' ' + m + 'Mx' + num(r, 'Mx') + 'of' + show(x);
                if (kind == 'A' && num(r, 'Up') != num(c, 'Up')) s += ' ' + m + 'Up' + num(r, 'Up') + 'of' + num(c, 'Up');
            }
            lines.add(s);
            if (kind == 'T') continue;
            String mode = (String) b.get('Mode__c');
            if (mode == (isBefore ? 'g' : 'ga') && (Decimal) b.get('RS__c') < (Decimal) a.get('RS__c')) b.addError('less');
            if (mode == 'gf' && isBefore && (Decimal) b.get('Tw__c') < (Decimal) a.get('Tw__c')) b.addError('less');
        }
        events.add(kind + (isBefore ? 'B ' : 'A ') + String.join(lines, ', '));
        next(kind + (isBefore ? 'B' : 'A'));
    }
    public static void rows(String kind, Boolean isBefore, String how, List<SObject> l) {
        if (off) return;
        List<String> names = new List<String>();
        for (SObject r : l) {
            names.add((String) r.get('Name') + ':' + num(r, 'Af'));
            if (how != 'D' && r.get('Mode__c') == (isBefore ? 'no' : 'noa')) r.addError('refused');
        }
        names.sort();
        String at = kind + (isBefore ? 'B' : 'A') + how;
        events.add(at + ' ' + String.join(names, ' '));
        next(at);
    }
    static void next(String at) {
        if (plan.isEmpty() || !plan[0].startsWith(at + ':')) return;
        List<String> p = plan.remove(0).split(':');
        events.add('{ ' + p[1] + ' ' + p[2].substringBefore('|'));
        if (p[1] == 'undone') { System.Savepoint sp = Database.setSavepoint(); run(p[2]); Database.rollback(sp); }
        else if (p[1] == 'caught') { try { run(p[2]); } catch (DmlException e) { events.add('caught ' + clean(e)); } }
        else run(p[2]);
        events.add('}');
    }
    static String clean(Exception e) {
        String s = e.getTypeName() + ' ';
        if (e instanceof DmlException) for (Integer i = 0; i < e.getNumDml(); i++) s += (i == 0 ? '' : ' & ') + e.getDmlIndex(i) + ' ' + e.getDmlType(i) + ' ' + e.getDmlMessage(i).substringBefore(':').left(60);
        else s += e.getMessage().left(80);
        return s.replaceAll('[a-zA-Z0-9]{15,18}', '<id>').replaceAll('\\s+', ' ');
    }
    static SObject row(String kind, String text) {
        List<String> p = text.split(',', -1);
        SObject r = kind == 'R' ? (SObject) new L2RgR__c() : kind == 'Q' ? (SObject) new L2RgQ__c() : (SObject) new L2RgS__c();
        if (ids.containsKey(p[0])) r.Id = ids.get(p[0]); else r.put('Name', p[0]);
        if (p.size() < 6) return r;
        if (p[1] != '') r.put('Amount__c', p[1] == 'null' ? null : Integer.valueOf(p[1]));
        if (p[2] != '') r.put('A__c', parents.get(p[2]).Id);
        if (p[3] != '' && kind != 'S') r.put('B__c', parents.get(p[3]).Id);
        if (p[4] != '') r.put('Kind__c', p[4]);
        if (p[5] != '') r.put('Mode__c', p[5]);
        return r;
    }
    static String shown(Boolean ok, List<Database.Error> l) { return ok ? 'y' : 'n ' + l[0].getStatusCode() + ' ' + l[0].getMessage().substringBefore(':').left(50) + (l.size() > 1 ? ' +' + (l.size() - 1) : ''); }
    // "<how>|<child>|<row>;<row>": how starts with the DML and ends in P if refused
    // rows let the others through.
    public static void run(String text) {
        List<String> p = text.split('\\|'); String how = p[0], kind = p[1];
        if (how == 'note') { SObject r = parents.get(p[2]).getSObjectType().newSObject(parents.get(p[2]).Id); r.put('Note__c', 'n'); update r; return; }
        if (how == 'delA') { delete parents.get(p[2]).getSObjectType().newSObject(parents.get(p[2]).Id); return; }
        if (how == 'undA') { undelete parents.get(p[2]).getSObjectType().newSObject(parents.get(p[2]).Id); return; }
        List<L2RgR__c> r = new List<L2RgR__c>(); List<L2RgQ__c> q = new List<L2RgQ__c>(); List<L2RgS__c> s = new List<L2RgS__c>();
        for (String t : p[2].split(';')) { SObject o = row(kind, t); if (kind == 'R') r.add((L2RgR__c) o); else if (kind == 'Q') q.add((L2RgQ__c) o); else s.add((L2RgS__c) o); }
        List<SObject> l = kind == 'R' ? (List<SObject>) r : kind == 'Q' ? (List<SObject>) q : (List<SObject>) s;
        Boolean all = !how.endsWith('P'); how = how.left(3); List<String> done = new List<String>();
        if (how == 'ins') for (Database.SaveResult x : Database.insert(l, all)) done.add(shown(x.isSuccess(), x.getErrors()));
        if (how == 'upd') for (Database.SaveResult x : Database.update(l, all)) done.add(shown(x.isSuccess(), x.getErrors()));
        if (how == 'del') for (Database.DeleteResult x : Database.delete(l, all)) done.add(shown(x.isSuccess(), x.getErrors()));
        if (how == 'und') for (Database.UndeleteResult x : Database.undelete(l, all)) done.add(shown(x.isSuccess(), x.getErrors()));
        if (how == 'ups') for (Database.UpsertResult x : kind == 'R' ? Database.upsert(r, all) : kind == 'Q' ? Database.upsert(q, all) : Database.upsert(s, all)) done.add(shown(x.isSuccess(), x.getErrors()));
        if (!all) events.add('= ' + String.join(done, ', '));
    }
    static String state() {
        List<String> s = new List<String>();
        for (String kind : new List<String>{'A', 'B', 'T'}) {
            Set<Id> some = new Set<Id>(); for (String n : parents.keySet()) some.add(parents.get(n).Id);
            for (SObject r : Database.query(READ.get(kind) + ' WHERE Id IN :some ORDER BY Name')) { List<String> v = new List<String>(); for (String f : SUMS.get(kind)) v.add(num(r, f)); s.add(r.get('Name') + ' ' + String.join(v, '/')); }
        }
        return String.join(s, ' ');
    }
    // start: the rows before the case, ";" between them, "-" before the ones in the
    // bin. modes: "p0=g,o0=v". Each statement can have nested ones after " / ".
    public static void go(String start, String modes, List<String> statements) {
        List<String> out = new List<String>();
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Rg'].Id); }
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2RgT__c> t = new List<L2RgT__c>{new L2RgT__c(Name = 't0'), new L2RgT__c(Name = 't1')}; insert t;
            List<L2RgA__c> a = new List<L2RgA__c>(); for (Integer i = 0; i < 3; i++) a.add(new L2RgA__c(Name = 'p' + i, T__c = t[i == 2 ? 1 : 0].Id)); insert a;
            List<L2RgB__c> b = new List<L2RgB__c>{new L2RgB__c(Name = 'o0'), new L2RgB__c(Name = 'o1')}; insert b;
            for (List<SObject> l : new List<List<SObject>>{t, a, b}) for (SObject r : l) parents.put((String) r.get('Name'), r);
            for (String kind : new List<String>{'R', 'Q', 'S'}) {
                List<SObject> l = new List<SObject>(), gone = new List<SObject>();
                for (String x : start.split(';')) if (x.removeStart('-').startsWith(kind.toLowerCase())) { SObject r = row(kind, x.removeStart('-')); l.add(r); if (x.startsWith('-')) gone.add(r); }
                if (l.isEmpty()) continue;
                insert l; for (SObject r : l) ids.put((String) r.get('Name'), r.Id);
                if (!gone.isEmpty()) delete gone;
            }
            if (modes != '') for (String m : modes.split(',')) { SObject r = parents.get(m.substringBefore('=')).getSObjectType().newSObject(parents.get(m.substringBefore('=')).Id); r.put('Mode__c', m.substringAfter('=')); update r; }
            out.add('0 ' + state());
            for (String x : statements) {
                List<String> p = x.split(' / '); events.clear(); plan = p.clone(); plan.remove(0);
                String result = 'saved'; off = false;
                try { run(p[0]); } catch (DmlException e) { result = 'REFUSED ' + clean(e); }
                off = true;
                out.add('# ' + p[0].substringBeforeLast('|')); out.addAll(events); out.add(result + (plan.isEmpty() ? '' : ' left ' + plan.size())); out.add('0 ' + state());
            }
        }
        System.assert(false, String.join(out, '\n'));
    }
}
