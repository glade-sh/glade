public class FiLog {
    public static List<String> calls = new List<String>(); public static String fault;
    static String lab(String s) {
        if (s.startsWith('001000000000001')) return 'LIT(' + s.length() + ')'; Id i; try { i = Id.valueOf(s); } catch (Exception e) { return null; }
        String n; for (FiTrig__c r : [SELECT Name FROM FiTrig__c WHERE Id = :i]) n = r.Name; for (Account r : [SELECT Name FROM Account WHERE Id = :i]) n = r.Name; return n + '(' + s.length() + ')';
    }
    public static String show(Object o) {
        if (o == null) return 'null'; List<String> t = new List<String>();
        if (o instanceof List<Object>) { if (o instanceof List<Id>) t.add('List<Id>'); if (o instanceof List<String>) t.add('List<String>'); if (o instanceof List<SObject>) t.add('List<SObject>'); List<String> z = new List<String>(); for (Object p : (List<Object>) o) z.add(show(p)); return '[' + String.join(t, ',') + '] size ' + z.size() + ' (' + String.join(z, '; ') + ')'; }
        if (o instanceof SObject) { SObject s = (SObject) o; List<String> f = new List<String>(s.getPopulatedFieldsAsMap().keySet()); f.sort(); return '[' + s.getSObjectType() + '] Name ' + (f.contains('Name') ? (String) s.get('Name') : '?') + ', fields ' + String.join(f, ' '); }
        if (o instanceof Id) t.add('Id'); if (o instanceof String) t.add('String'); if (o instanceof Integer) t.add('Integer'); if (o instanceof Long) t.add('Long'); if (o instanceof Decimal) t.add('Decimal'); if (o instanceof Double) t.add('Double'); if (o instanceof Date) t.add('Date'); if (o instanceof Datetime) t.add('Datetime'); if (o instanceof Boolean) t.add('Boolean');
        String s = o instanceof String || o instanceof Id ? lab(String.valueOf(o)) : null; return '[' + String.join(t, ',') + '] ' + (s == null ? JSON.serialize(o) : s);
    }
    public static void take(List<Object> l) { if (l == null) { calls.add('null list'); return; } List<String> z = new List<String>(); if (l.size() < 6) for (Object o : l) z.add(show(o)); calls.add('size ' + l.size() + ' {' + String.join(z, ' ; ') + '}'); }
}
