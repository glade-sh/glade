public class L2TwLog {
    public static List<String> events = new List<String>();
    public static Boolean off = true;
    // left refuses an A without anything left, in its before or after trigger.
    public static String guard = '';
    // Statements still to run, each "<trigger run>:<statements>": I, U, D and N are
    // the after triggers of the child, AB to TA those of the parents.
    public static List<String> plan = new List<String>();
    public static L2TwTop__c t;
    public static List<L2TwA__c> a;
    public static L2TwB__c b;
    public static Map<String, L2TwRow__c> rs;
    // What a query reads now: total and what is left, for A also the total of the
    // top through a formula.
    public static String stored() {
        L2TwA__c x = [SELECT Total__c, Cnt__c, Rev__c, Left__c, Up__c FROM L2TwA__c WHERE Id = :a[0].Id];
        L2TwB__c y = [SELECT Total__c, Cnt__c, Rev__c, Left__c FROM L2TwB__c WHERE Id = :b.Id];
        L2TwTop__c z = [SELECT Total__c, Left__c FROM L2TwTop__c WHERE Id = :t.Id];
        return 'A ' + x.Total__c + '/' + x.Cnt__c + '/' + x.Rev__c + ' left ' + x.Left__c + ' up ' + x.Up__c + ' B ' + y.Total__c + '/' + y.Cnt__c + '/' + y.Rev__c + ' left ' + y.Left__c + ' T ' + z.Total__c + ' left ' + z.Left__c;
    }
    static String value(String kind, SObject r) {
        String s = r.get('Total__c') + (kind == 'T' ? '' : '/' + r.get('Cnt__c') + '/' + r.get('Rev__c')) + ' left ' + r.get('Left__c');
        return kind == 'A' ? s + ' up ' + r.get('Up__c') : s;
    }
    public static void parent(String kind, Boolean isBefore, List<SObject> old, List<SObject> now) {
        if (off) return;
        String at = kind + (isBefore ? 'B' : 'A');
        List<String> s = new List<String>();
        for (Integer i = 0; i < now.size(); i++) {
            s.add(now[i].get('Name') + ' ' + value(kind, old[i]) + ' > ' + value(kind, now[i]));
            if (kind != 'T' && isBefore) now[i].put('Stamp__c', now[i].get('Left__c'));
            if (kind == 'A' && guard == at && (Decimal) now[i].get('Left__c') < 0) now[i].addError('overdrawn');
        }
        events.add(at + ' ' + String.join(s, ', ') + ' | ' + stored());
        next(at);
    }
    public static void rows(String kind, List<L2TwRow__c> l) {
        if (off) return;
        events.add('R' + kind + ' formula ' + l[0].Atotal__c);
        next(kind);
    }
    public static void next(String at) {
        if (off || plan.isEmpty() || !plan[0].startsWith(at + ':')) return;
        String todo = plan.remove(0).substringAfter(':');
        events.add(at + ' ' + todo + ' ' + stored());
        try { run(todo); } catch (DmlException e) { events.add('refused ' + e.getDmlMessage(0)); }
        events.add('end ' + stored());
    }
    public static L2TwRow__c row(String name, Integer amount, Integer parent) { return new L2TwRow__c(Name = name, Amount__c = amount, A__c = a[parent].Id, B__c = b.Id); }
    public static L2TwRow__c old(String name, Integer amount) { return new L2TwRow__c(Id = rs.get(name).Id, Amount__c = amount); }
    static void run(String how) {
        if (how == 'insert') insert row('x', 1, 0);
        if (how == 'insertq') insert row('x', 1, 1);
        if (how == 'update') update old('b', 8);
        if (how == 'delete') delete new L2TwRow__c(Id = rs.get('b').Id);
        if (how == 'rev') insert new L2TwRev__c(Name = 'x', Amount__c = 3, A__c = a[0].Id, B__c = b.Id);
        if (how == 'noteA') update new L2TwA__c(Id = a[0].Id, Note__c = 'n');
        if (how == 'noteB') update new L2TwB__c(Id = b.Id, Note__c = 'n');
        if (how == 'noteT') update new L2TwTop__c(Id = t.Id, Note__c = 'n');
        if (how == 'ruleA') update new L2TwA__c(Id = a[0].Id, Note__c = 'x');
        if (how == 'ruleB') update new L2TwB__c(Id = b.Id, Note__c = 'x');
    }
}
