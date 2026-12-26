public class L2Sv {
    static Boolean off = true;
    static List<String> events = new List<String>();
    static List<String> out = new List<String>();
    static String show(SObject r, String f) { Object v = r.get(f); return v == null ? '-' : v instanceof Date ? '' + ((Date) v).day() : '' + v; }
    public static void parent(String kind, Boolean isBefore, List<SObject> old, List<SObject> now) {
        if (off) return;
        List<String> lines = new List<String>();
        for (Integer i = 0; i < now.size(); i++) lines.add((String) now[i].get('Name') + ' ' + show(old[i], 'R1__c') + '>' + show(now[i], 'R1__c'));
        events.add(kind + (isBefore ? 'B ' : 'A ') + String.join(lines, ', '));
    }
    static SObject make(String name) { return (SObject) Type.forName(name).newInstance(); }
    // "<name>,<amount>,<kind>,<parent>,<note>": an empty part is left out.
    static SObject row(String k, String text, Map<String, SObject> known) {
        List<String> p = text.split(',', -1);
        SObject r = make('L2Sv' + k + 'C__c');
        if (known.containsKey(p[0])) r.Id = known.get(p[0]).Id; else r.put('Name', p[0]);
        if (p[1] != '') { Integer n = p[1] == 'null' ? null : Integer.valueOf(p[1]); r.put('Amount__c', n); r.put('Day__c', n == null ? null : Date.newInstance(2026, 5, 10 + n)); }
        if (p[2] != '') r.put('Kind__c', p[2]);
        if (p[3] != '') r.put('P__c', known.get(p[3]).Id);
        if (p.size() > 4) r.put('Note__c', p[4]);
        return r;
    }
    static List<SObject> rows(String k, String text, Map<String, SObject> known) {
        List<SObject> l = (List<SObject>) Type.forName('List<L2Sv' + k + 'C__c>').newInstance();
        for (String t : text.split(';')) l.add(row(k, t, known));
        return l;
    }
    static void one(String k, Boolean two, Boolean over, String text, Boolean rule) {
        List<String> p = text.split('\\|', -1);
        Map<String, SObject> known = new Map<String, SObject>(); List<SObject> gs;
        List<SObject> ps = (List<SObject>) Type.forName('List<L2Sv' + k + 'P__c>').newInstance();
        for (Integer i = 0; i < 2; i++) { SObject r = make('L2Sv' + k + 'P__c'); r.put('Name', p[0] + i); if (i == 0) { gs = new List<SObject>(); for (Integer j = 0; j < 2; j++) { SObject g = make('L2Sv' + k + 'G__c'); g.put('Name', 'g' + j); insert g; gs.add(g); } } r.put('G__c', gs[0].Id); ps.add(r); known.put('p' + i, r); }
        insert ps;
        Boolean gone = p[2] == 'und';
        if (p[1] != '') { List<SObject> l = rows(k, p[1], known); insert l; for (SObject r : l) known.put((String) r.get('Name'), r); }
        if (p[2].endsWith('P')) {
            SObject r = make('L2Sv' + k + 'P__c'); if (p[3] == 'new') { r.put('Name', 'new'); r.put('G__c', gs[0].Id); } else r.Id = known.get(p[3]).Id;
            if (p[2] == 'undP') delete r;
            L2SvSet__c s = new L2SvSet__c(SetupOwnerId = UserInfo.getOrganizationId(), On__c = rule); if (!rule) insert s;
            if (rule) return;
            events.clear(); off = false; String result = 'saved';
            try {
                if (p[2] == 'insP') insert r;
                if (p[2] == 'delP') delete r;
                if (p[2] == 'undP') undelete r;
                if (p[2] == 'noteP') { r.put('Seen__c', 'n'); update r; }
                if (p[2] == 'movP') { r.put('G__c', gs[1].Id); update r; }
            } catch (DmlException e) { result = 'REFUSED ' + e.getNumDml() + ' ' + e.getDmlMessage(0); }
            off = true; delete s;
            out.add(p[0] + ' ' + result + ' [' + String.join(events, '; ') + ']'); return;
        }
        List<SObject> l = rows(k, p[3], known);
        if (gone) delete l;
        L2SvSet__c s = new L2SvSet__c(SetupOwnerId = UserInfo.getOrganizationId(), On__c = rule);
        insert s;
        events.clear(); off = false; String result = 'saved';
        try {
            if (p[2] == 'ins') insert l;
            if (p[2] == 'upd') update l;
            if (p[2] == 'del') delete l;
            if (p[2] == 'und') undelete l;
            if (p[2] == 'ups') Database.upsert(l);
        } catch (DmlException e) { result = 'REFUSED ' + e.getNumDml() + ' ' + e.getDmlMessage(0); }
        off = true;
        delete s;
        if (rule) { out.add('rule: ' + result); return; }
        List<String> now = new List<String>();
        Set<Id> some = new Set<Id>{ps[0].Id, ps[1].Id};
        for (SObject r : Database.query('SELECT Name, R1__c, Seen__c' + (two ? ', R2__c' : '') + ' FROM L2Sv' + k + 'P__c WHERE Id IN :some ORDER BY Name'))
            now.add(show(r, 'R1__c') + (two ? '/' + show(r, 'R2__c') : '') + (r.get('Seen__c') == null ? '' : ' flow') + ' ' + [SELECT COUNT() FROM L2SvLog__c WHERE Name = :(String) r.get('Name')]);
        out.add(p[0] + ' ' + result + ' [' + String.join(events, '; ') + '] ' + String.join(now, ', '));
    }
    // Each case: "<name>|<rows before>|<DML>|<rows>", without and with a rule that refuses any update of a parent.
    public static void go(String k, Boolean two, Boolean over, List<String> cases) {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Sv'].Id); }
        System.runAs(new User(Id = UserInfo.getUserId())) { for (String c : cases) { one(k, two, over, c, false); one(k, two, over, c, true); } }
        System.assert(false, '\n' + String.join(out, '\n'));
    }
}
