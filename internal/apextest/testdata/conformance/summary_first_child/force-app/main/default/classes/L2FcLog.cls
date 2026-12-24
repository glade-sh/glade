public class L2FcLog {
    public static List<String> events = new List<String>();
    public static Boolean off = true, change = false;
    // The roll-ups over the rows without a trigger (Q) or with one (V).
    public static String kind = 'Q';
    static String value(SObject r) {
        if (r == null) return 'none';
        List<String> s = new List<String>();
        for (String f : new List<String>{'Sum', 'Cnt', 'High', 'Low', 'Left', 'Twice', 'Zero', 'Min'}) s.add('' + r.get(f + kind + '__c'));
        return String.join(s, '/');
    }
    public static void parent(String at, List<SObject> old, List<SObject> now) {
        if (off) return;
        List<String> s = new List<String>();
        for (Integer i = 0; i < (old == null ? now : old).size(); i++) s.add((String) (old == null ? now : old)[i].get('Name') + ' ' + value(old == null ? null : old[i]) + ' > ' + value(now == null ? null : now[i]));
        events.add(at + ' ' + String.join(s, ', '));
    }
    static String formulas(L2FcV__c r) { return r == null ? 'none' : r.Num__c + '|' + r.Txt__c + '|' + r.Both__c + '|' + r.By__c + '|' + r.Tot__c; }
    public static void rows(String at, List<L2FcV__c> old, List<L2FcV__c> now) {
        if (off || kind != 'V') return;
        events.add(at + ' ' + formulas(old == null ? null : old[0]) + ' > ' + formulas(now == null ? null : now[0]));
        if (change && at == 'BU') { now[0].Amount__c = 9; events.add('changed ' + formulas(now[0])); }
    }
}
