public class L2NrLog {
    public static List<String> events = new List<String>();
    public static Boolean off = true, wide = false, tops = false, guard = false;
    // Nested statements still to run, each "<trigger run>:<statements>", as AI:insert+update.
    public static List<String> plan = new List<String>();
    public static List<L2NrParent__c> ps;
    public static Map<String, L2NrRow__c> rs;
    static String value(L2NrParent__c p) { return p.Total__c + '/' + p.Cnt__c + (wide ? '/' + p.High__c + '/' + p.Low__c : ''); }
    // What a query reads now: each parent, and the number of rows.
    public static String stored() {
        List<String> s = new List<String>();
        for (L2NrParent__c p : [SELECT Name, Total__c, Cnt__c, High__c, Low__c FROM L2NrParent__c WHERE Id IN :ps ORDER BY Name]) s.add(p.Name + ' ' + value(p));
        return String.join(s, ' ') + ' #' + [SELECT COUNT() FROM L2NrRow__c WHERE Parent__c IN :ps];
    }
    public static void parent(Boolean isBefore, List<L2NrParent__c> old, List<L2NrParent__c> now) {
        if (off) return;
        List<String> s = new List<String>();
        for (Integer i = 0; i < now.size(); i++) {
            s.add(now[i].Name + ' ' + value(old[i]) + '>' + value(now[i]));
            if (guard && isBefore && (now[i].Total__c < old[i].Total__c || now[i].Cnt__c < old[i].Cnt__c)) now[i].addError('may not decrease');
        }
        events.add((isBefore ? 'PB ' : 'PA ') + String.join(s, ' ') + ' | ' + stored());
        next(isBefore ? 'PB' : 'PA');
    }
    public static void top(Boolean isBefore, List<L2NrTop__c> old, List<L2NrTop__c> now) {
        if (off || !tops) return;
        for (Integer i = 0; i < now.size(); i++) events.add((isBefore ? 'TB ' : 'TA ') + old[i].Total__c + '>' + now[i].Total__c + ' | ' + [SELECT Total__c FROM L2NrTop__c WHERE Id = :now[i].Id].Total__c);
    }
    public static void rows(Boolean isBefore, String kind, List<L2NrRow__c> l) {
        if (off) return;
        for (L2NrRow__c r : l) if (isBefore && r.Mode__c == 'no' && kind != 'D') r.addError('refused');
        next((isBefore ? 'B' : 'A') + kind);
    }
    static void next(String at) {
        if (plan.isEmpty() || !plan[0].startsWith(at + ':')) return;
        String todo = plan.remove(0).substringAfter(':');
        events.add(at + ' ' + todo + ' ' + stored());
        for (String how : todo.split('\\+')) run(how);
        events.add('end ' + stored());
    }
    public static L2NrRow__c row(String name, Integer amount, Integer parent) { return new L2NrRow__c(Name = name, Amount__c = amount, Parent__c = ps[parent].Id); }
    static L2NrRow__c changed(String name, Integer amount) { return new L2NrRow__c(Id = rs.get(name).Id, Amount__c = amount); }
    static void run(String how) {
        if (how == 'insert') insert row('x', 7, 0);
        if (how == 'insertq') insert row('x', 7, 1);
        if (how == 'insert2') insert new List<L2NrRow__c>{row('x', 7, 1), row('y', 8, 0)};
        if (how == 'update') update changed('a', 4);
        if (how == 'insertmid') insert row('x', 2, 0);
        if (how == 'insertlow') insert row('x', 0, 0);
        if (how == 'updatemid') update changed('b', 3);
        if (how == 'upsertmid') upsert new List<L2NrRow__c>{changed('b', 3), row('x', 2, 0)};
        if (how == 'same') update new L2NrRow__c(Id = rs.get('a').Id, Mode__c = 'x');
        if (how == 'lesscaught') try { update changed('b', 1); } catch (DmlException e) { events.add('caught'); }
        if (how == 'less') update changed('b', 1);
        if (how == 'delete') delete new L2NrRow__c(Id = rs.get('b').Id);
        if (how == 'undelete') undelete new L2NrRow__c(Id = rs.get('z').Id);
        if (how == 'upsert') upsert new List<L2NrRow__c>{changed('a', 4), row('x', 7, 0)};
        if (how == 'upsertnew') upsert new List<L2NrRow__c>{row('x', 7, 0), row('y', 8, 0)};
        if (how == 'upsertold') upsert new List<L2NrRow__c>{changed('a', 4), changed('b', 5)};
        if (how == 'upsertone') upsert row('x', 7, 0);
        if (how == 'move') update new L2NrRow__c(Id = rs.get('a').Id, Parent__c = ps[1].Id);
        if (how == 'parent') update new L2NrParent__c(Id = ps[0].Id, Note__c = 'n');
        if (how == 'part' || how == 'uppart') {
            List<L2NrRow__c> l = new List<L2NrRow__c>{row('x', 7, 0), row('y', 8, 0)}; l[1].Mode__c = 'no';
            if (how == 'part') events.add('' + Database.insert(l, false)[1].isSuccess()); else events.add('' + Database.upsert(l, false)[1].isSuccess());
        }
        if (how == 'caught') { List<L2NrRow__c> l = new List<L2NrRow__c>{row('x', 7, 0), row('y', 8, 0)}; l[1].Mode__c = 'no'; try { insert l; } catch (DmlException e) { events.add('caught'); } }
        if (how == 'undone') { System.Savepoint s = Database.setSavepoint(); insert row('x', 7, 0); Database.rollback(s); events.add('undone'); }
    }
}
