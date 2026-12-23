public class L2UfLog {
    public class BoomException extends Exception {}
    public static List<String> events = new List<String>();
    public static Boolean off = false;
    public static Boolean brief = false;
    public static Integer runs = 0;
    public static Boolean olds = false;
    public static System.Savepoint outside;
    public static List<L2Row__c> nested;
    public static String nestedHow;
    public static void row(Boolean isBefore, Boolean isInsert, List<L2Row__c> rows, List<L2Row__c> old, Map<Id, L2Row__c> newMap, Map<Id, L2Row__c> oldMap, Integer size) {
        if (off) return;
        List<String> names = new List<String>();
        for (L2Row__c r : rows) names.add(r.Name + (r.Seen__c == null ? '' : '~' + r.Seen__c));
        if (brief && names.size() > 2) names = new List<String>{names[0], names[names.size() - 1]};
        events.add((isBefore ? 'B' : 'A') + (isInsert ? 'I' : 'U') + size + '[' + String.join(names, ' ') + '] run ' + (++runs) + ' old ' + (old == null ? 'null' : '' + old.size()) + ' maps ' + (newMap == null ? 'null' : '' + newMap.size()) + '/' + (oldMap == null ? 'null' : '' + oldMap.size()));
        if (olds && oldMap != null) for (L2Row__c r : rows) events.add('old ' + r.Name + ' ' + (oldMap.get(r.Id) == null ? 'none' : oldMap.get(r.Id).Name));
    }
    public static void other(String o, Boolean isBefore, Boolean isInsert, List<SObject> rows, Boolean total) {
        if (off) return;
        List<String> names = new List<String>();
        for (SObject r : rows) names.add((String) r.get('Name') + (total ? '=' + r.get('Total__c') : ''));
        events.add(o + (isBefore ? 'B' : 'A') + (isInsert ? 'I' : 'U') + rows.size() + '[' + String.join(names, ' ') + ']');
    }
    // Modes that do more than refuse a row, one run each.
    public static void act(Boolean isBefore, L2Row__c r) {
        if (off || r.Mode__c == null) return;
        if (isBefore && r.Mode__c.startsWith('sp')) {
            if (r.Mode__c == 'spx') Database.rollback(outside);
            else try { Database.rollback(outside); events.add('rolled back'); } catch (Exception e) { events.add('rollback ' + e.getTypeName() + ' ' + e.getMessage()); }
            if (r.Mode__c == 'sp') r.addError('refused before');
        }
        if (isBefore && r.Mode__c == 'qboom') { Integer n = [SELECT COUNT() FROM L2Mark__c]; insert new L2Mark__c(Name = 'q'); throw new BoomException('qboom'); }
        if (nested == null || r.Mode__c != (isBefore ? 'upb' : 'upa')) return;
        List<L2Row__c> l = nested; nested = null;
        List<String> s = new List<String>();
        if (nestedHow == 'delete') { delete l; s.add('deleted'); }
        else for (Database.UpsertResult u : nestedHow == 'ext' ? Database.upsert(l, L2Row__c.Ext__c, false) : Database.upsert(l, false)) s.add(u.isSuccess() ? 'ok' + (u.isCreated() ? ' new' : '') : '' + u.getErrors()[0].getStatusCode());
        events.add('nested ' + String.join(s, ' ') + ' total ' + [SELECT Total__c FROM L2Parent__c].Total__c);
    }
}
