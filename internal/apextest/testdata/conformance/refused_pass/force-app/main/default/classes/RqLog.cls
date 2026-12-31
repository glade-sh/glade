public class RqLog {
    public static Boolean active = false;
    public static List<String> log = new List<String>();
    public static void run(String side, Boolean before, Boolean isNew, List<SObject> rows) {
        if (side == 'C' && active) for (SObject r : rows) if (r.get('Hint__c') == (before ? 'early' : 'late')) r.addError('trigger says no');
        if (!active) return;
        List<String> s = new List<String>();
        for (SObject r : rows) s.add(r.get('Name') + (side == 'P' ? ':' + r.get('Total__c') + '/' + r.get('Note__c') : ''));
        log.add(side + (before ? 'B' : 'A') + (isNew ? 'I' : 'U') + (rows.size() > 9 ? '' + rows.size() : '[' + String.join(s, ' ') + ']'));
    }
}
