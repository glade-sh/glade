public class DpLog {
    public static Boolean active = false;
    public static List<String> log = new List<String>();
    // The text of a Decimal has its decimal places: 10, 10.0 and 10.00 differ.
    public static String show(String side, SObject r) { return side == 'P' ? r.get('Sum__c') + '/' + r.get('Low__c') + '/' + r.get('High__c') : '' + r.get('Amount__c'); }
    public static void run(String side, Boolean before, Boolean isNew, List<SObject> rows, Map<Id, SObject> old) {
        if (side == 'C' && before && isNew) for (SObject r : rows) if (r.get('Name') == 'trigger') r.put('Amount__c', 10.0);
        if (!active) return;
        List<String> s = new List<String>();
        for (SObject r : rows) s.add(r.get('Name') + ':' + (isNew ? '' : show(side, old.get(r.Id)) + '>') + show(side, r));
        log.add(side + (before ? 'B' : 'A') + (isNew ? 'I' : 'U') + '[' + String.join(s, ' ') + ']');
    }
}
