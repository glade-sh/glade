public inherited sharing class PcrRelay68 {
    public static String fromTrigger;
    public static Boolean armed = false;
    public static Schema.SObjectType token(String type) { return Schema.getGlobalDescribe().get(type.toLowerCase()); }
    public static String loadedMap(String type) {
        Schema.SObjectType t = token(type);
        if (t == null) return 'ABSENT';
        Map<String, Object> m = t.newSObject(null, true).getPopulatedFieldsAsMap();
        List<String> keys = new List<String>(m.keySet());
        keys.sort();
        List<String> parts = new List<String>();
        for (String k : keys) parts.add(k + '=' + String.valueOf(m.get(k)));
        return String.join(parts, ',');
    }
    public static List<SObject> rows(String type, Integer n, Boolean loaded) {
        Schema.SObjectType t = token(type);
        Map<String, Schema.SObjectField> fields = t.getDescribe().fields.getMap();
        List<String> names = new List<String>(fields.keySet());
        names.sort();
        List<SObject> out = new List<SObject>();
        for (Integer i = 0; i < n; i++) {
            SObject row = t.newSObject(null, loaded);
            for (String key : names) {
                Schema.DescribeFieldResult f = fields.get(key).getDescribe();
                if (!f.isCreateable() || f.isNillable() || f.isDefaultedOnCreate() || row.get(f.getName()) != null) continue;
                Object v = fill(f, i);
                if (v != null) row.put(f.getName(), v);
            }
            out.add(row);
        }
        return out;
    }
    public static String go(String type, Integer n, String mode) {
        if (token(type) == null) return 'ABSENT';
        return run(rows(type, n, true), mode);
    }
    public static String run(List<SObject> rows, String mode) {
        Savepoint sp = Database.setSavepoint();
        try {
            if (mode == 'statement' || mode == 'msg') {
                insert rows;
            } else if (mode == 'user') {
                insert as user rows;
            } else if (mode == 'system') {
                insert as system rows;
            } else if (mode == 'dbAll') {
                Database.insert(rows, true);
            } else {
                List<String> parts = new List<String>();
                for (Database.SaveResult r : Database.insert(rows, false)) {
                    parts.add(r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()) + JSON.serialize(r.getErrors()[0].getFields()));
                }
                return String.join(parts, ',');
            }
            return 'ok';
        } catch (DmlException e) {
            if (mode == 'msg') return e.getDmlMessage(0);
            return String.valueOf(e.getDmlType(0)) + '@' + e.getDmlIndex(0) + JSON.serialize(e.getDmlFieldNames(0));
        } catch (Exception e) {
            return e.getTypeName() + ':' + e.getMessage();
        } finally {
            Database.rollback(sp);
        }
    }
    private static Object fill(Schema.DescribeFieldResult f, Integer i) {
        Schema.DisplayType k = f.getType();
        if (k == Schema.DisplayType.STRING || k == Schema.DisplayType.TEXTAREA) { String v = 'P' + i; return f.getLength() > 0 && v.length() > f.getLength() ? v.left(f.getLength()) : v; }
        if (k == Schema.DisplayType.EMAIL) return 'p' + i + '@example.invalid';
        if (k == Schema.DisplayType.BOOLEAN) return false;
        if (k == Schema.DisplayType.DATE) return Date.today();
        if (k == Schema.DisplayType.DATETIME) return System.now();
        if (k == Schema.DisplayType.TIME) return Time.newInstance(1, 0, 0, 0);
        if (k == Schema.DisplayType.INTEGER) return 1;
        if (k == Schema.DisplayType.DOUBLE || k == Schema.DisplayType.CURRENCY || k == Schema.DisplayType.PERCENT) return 1;
        return null;
    }
}
