public class L2Se {
    static Boolean off = true;
    // "<trigger run>:<way>:<statement>", taken by the first run that fits.
    static String plan = '';
    static List<String> events = new List<String>();
    static List<String> out = new List<String>();
    static Map<String, SObject> known = new Map<String, SObject>();
    public static void run(String kind, Boolean isBefore, String how, List<SObject> old, List<SObject> now) {
        if (off) return;
        List<String> s = new List<String>(); List<SObject> l = how == 'D' ? old : now;
        for (Integer i = 0; i < l.size(); i++) s.add((String) l[i].get('Name') + (kind == 'G' || kind == 'P' ? ' ' + old[i].get('Sum__c') + '>' + now[i].get('Sum__c') : ''));
        String at = kind + (isBefore ? 'B' : 'A') + how;
        events.add(at + ' ' + String.join(s, ', '));
        if (!plan.startsWith(at + ':')) return;
        List<String> p = plan.split(':'); plan = '';
        events.add('{ ' + p[2]);
        if (p[1] == 'caught') { try { run(p[2], true); } catch (Exception e) { events.add('caught ' + clean(e)); } }
        else run(p[2], p[1] != 'part');
        events.add('}');
    }
    static String clean(String s) { return s.replaceAll('[a-zA-Z0-9]{15,18}', '<id>').replaceAll('Class\\.L2Se\\.run: line [0-9]+', 'line').replaceAll('Flow_[0-9a-zA-Z]+', 'Flow').replaceAll('\\s+', ' ').replaceAll('[-0-9]+ \\([-0-9]+\\)', '<error id>').left(420); }
    static String clean(Exception e) {
        String s = e.getTypeName() + ' ' + clean(e.getMessage());
        if (e instanceof DmlException) for (Integer i = 0; i < e.getNumDml(); i++) s += ' & ' + e.getDmlIndex(i) + ' ' + e.getDmlType(i) + ' ' + e.getDmlFieldNames(i) + ' ' + clean(e.getDmlMessage(i));
        return s;
    }
    static SObject make(String o) { return (SObject) Type.forName('L2Se' + o + '__c').newInstance(); }
    // "<dml> <object> <name>[ <field>=<value>]...;...": the parents by name.
    static void run(String text, Boolean all) {
        List<String> head = text.split(' '); String how = head[0], o = head[1];
        List<SObject> l = (List<SObject>) Type.forName('List<L2Se' + o + '__c>').newInstance();
        for (String part : text.substringAfter(how + ' ' + o + ' ').split(';')) {
            List<String> p = part.split(' '); SObject r = make(o);
            if (known.containsKey(p[0])) r.Id = known.get(p[0]).Id; else r.put('Name', p[0]);
            for (Integer i = 1; i < p.size(); i++) {
                String f = p[i].substringBefore('='), v = p[i].substringAfter('=');
                if (f == 'P' || f == 'G') r.put(f + '__c', known.get(v).Id);
                else if (f == 'Amount') r.put('Amount__c', v == 'null' ? null : Integer.valueOf(v));
                else r.put(f + '__c', v);
            }
            l.add(r);
        }
        List<Object> rs = new List<Object>(); List<String> s = new List<String>();
        if (how == 'insert') for (Database.SaveResult r : Database.insert(l, all)) s.add(r.isSuccess() ? 'y' : 'n ' + shown(r.getErrors()));
        if (how == 'update') for (Database.SaveResult r : Database.update(l, all)) s.add(r.isSuccess() ? 'y' : 'n ' + shown(r.getErrors()));
        if (how == 'delete') for (Database.DeleteResult r : Database.delete(l, all)) s.add(r.isSuccess() ? 'y' : 'n ' + shown(r.getErrors()));
        if (how == 'undelete') for (Database.UndeleteResult r : Database.undelete(l, all)) s.add(r.isSuccess() ? 'y' : 'n ' + shown(r.getErrors()));
        if (!all) events.add('= ' + String.join(s, ', '));
    }
    static String shown(List<Database.Error> l) { List<String> s = new List<String>(); for (Database.Error e : l) s.add(e.getStatusCode() + ' ' + clean(e.getMessage()) + ' ' + e.getFields()); return String.join(s, ' + '); }
    static String state() {
        List<String> s = new List<String>();
        for (L2SeG__c r : [SELECT Name, Sum__c FROM L2SeG__c ORDER BY Name]) s.add(r.Name + ' ' + r.Sum__c);
        for (L2SeP__c r : [SELECT Name, Sum__c, Note__c, Num__c, Short__c, Small__c, Pick__c FROM L2SeP__c ORDER BY Name]) s.add(r.Name + ' ' + r.Sum__c + ' ' + r.Note__c + ' ' + r.Num__c + ' ' + r.Short__c + ' ' + r.Small__c + ' ' + r.Pick__c);
        for (L2SeC__c r : [SELECT Name, Amount__c, Note__c FROM L2SeC__c ORDER BY Name]) s.add(r.Name + ' ' + r.Amount__c + ' ' + r.Note__c);
        for (L2SeN__c r : [SELECT Name, Note__c FROM L2SeN__c ORDER BY Name]) s.add(r.Name + ' ' + r.Note__c);
        return String.join(s, ', ');
    }
    // p1 has the mode, p2 has none; g has both.
    public static void go(String mode, List<String> cases) {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Se'].Id); }
        System.runAs(new User(Id = UserInfo.getUserId())) {
            L2SeG__c g = new L2SeG__c(Name = 'g'); insert g;
            List<L2SeP__c> p = new List<L2SeP__c>{new L2SeP__c(Name = 'p1', G__c = g.Id, Zero__c = 0, Mode__c = mode), new L2SeP__c(Name = 'p2', G__c = g.Id)}; insert p;
            known.put('g', g); known.put('p1', p[0]); known.put('p2', p[1]);
            List<L2SeC__c> c = new List<L2SeC__c>{new L2SeC__c(Name = 'c1', P__c = p[0].Id, Amount__c = 3), new L2SeC__c(Name = 'c2', P__c = p[1].Id, Amount__c = 4), new L2SeC__c(Name = 'c3', P__c = p[0].Id, Amount__c = 6), new L2SeC__c(Name = 'c4', P__c = p[0].Id), new L2SeC__c(Name = 'c0', P__c = p[0].Id, Amount__c = 0)}; insert c;
            for (L2SeC__c r : c) known.put(r.Name, r);
            L2SeN__c n = new L2SeN__c(Name = 'n1', P__c = p[0].Id); insert n; known.put('n1', n);
            delete c[2];
            insert new L2SeSet__c(SetupOwnerId = UserInfo.getOrganizationId(), On__c = true);
            for (String x : cases) {
                System.Savepoint sp = Database.setSavepoint();
                events.clear(); plan = x.substringAfter(' / '); String text = x.substringBefore(' / '); Boolean all = !text.startsWith('part ');
                String r = 'saved'; off = false;
                try { run(text.removeStart('part '), all); } catch (Exception e) { r = 'REFUSED ' + clean(e); }
                off = true;
                out.add('# ' + x); out.addAll(events); out.add(r + (plan == '' ? '' : ' left')); out.add(state());
                Database.rollback(sp);
            }
        }
        System.assert(false, '\n' + String.join(out, '\n'));
    }
}
