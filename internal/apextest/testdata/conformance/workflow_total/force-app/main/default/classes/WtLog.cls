public class WtLog {
    public static Boolean active = false;
    public static List<String> log = new List<String>();
    public static void add(String s) { if (active) log.add(s); }
    static String n(Object v) { return v == null ? 'null' : String.valueOf(((Decimal) v).intValue()); }
    static String show(String side, SObject r) { return side == 'P' ? n(r.get('Total__c')) + '/' + n(r.get('Most__c')) : n(r.get('Amount__c')); }
    // B or A, parent or child, then each row's old>new. The after trigger of a child adds the totals that a query finds.
    public static void run(String kind, String side, Boolean before, Boolean isNew, List<SObject> rows, Map<Id, SObject> old) {
        if (!active) return;
        List<String> s = new List<String>(); Set<Id> up = new Set<Id>();
        for (SObject r : rows) {
            s.add(r.get('Name') + ':' + (isNew ? '' : show(side, old.get(r.Id)) + '>') + show(side, r));
            if (side == 'C') up.add((Id) r.get('Up__c'));
        }
        String line = side + (before ? 'B' : 'A') + (isNew ? 'I' : 'U') + rows.size() + '[' + String.join(s, ' ') + ']';
        if (side == 'C' && !before) { List<String> q = new List<String>(); for (SObject p : Database.query('SELECT Name, Total__c, Most__c FROM Wt' + kind + 'P__c WHERE Id IN :up ORDER BY Name')) q.add(p.get('Name') + '=' + show('P', p)); line += '{' + String.join(q, ' ') + '}'; }
        log.add(line);
        if (side == 'P' && before && !isNew) for (SObject r : rows) if (r.get('Name') == 'guard' && (Decimal) r.get('Total__c') > 5) r.addError('guard limit');
    }
}
