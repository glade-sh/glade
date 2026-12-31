public class WrLog {
    public static Boolean active = false;
    public static String veto = '';
    public static Integer saves = 0;
    public static List<String> log = new List<String>();
    public static void add(String s) { if (active) log.add(s); }
    static String show(SObject r) { return r.get('Note__c') + '/' + r.get('Fired__c') + '/' + r.get('Score__c'); }
    public static void run(Boolean before, Boolean isNew, List<SObject> rows, Map<Id, SObject> old) {
        if (!active) return;
        List<String> s = new List<String>(); Boolean refire = false;
        for (SObject r : rows) { s.add(r.get('Name') + ':' + (isNew ? '' : show(old.get(r.Id)) + '>') + show(r)); refire = refire || !isNew && r.get('Fired__c') == true && r.get('Score__c') == null; }
        log.add((before ? 'B' : 'A') + (isNew ? 'I' : '') + rows.size() + '[' + String.join(s, ' ') + ']');
        if (!refire || before != (veto == 'before')) return;
        saves++;
        for (SObject r : rows) {
            String name = (String) r.get('Name');
            // steps refuses one more row in every attempt of a workflow save.
            if ((veto == 'before' || veto == 'after') && name == 'bad' || veto == 'steps' && name == 'bad' + saves) r.addError('veto refire ' + saves);
        }
    }
}
