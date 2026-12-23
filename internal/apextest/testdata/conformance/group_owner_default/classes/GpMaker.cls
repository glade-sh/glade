@IsTest
public without sharing class GpMaker {
    public static String make(Integer count, Boolean defaults, Boolean asSystem) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get('group');
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < count; i++) {
            SObject row = token.newSObject(null, defaults);
            row.put('Name', 'NP' + (i + 1));
            rows.add(row);
        }
        try {
            if (asSystem) { insert as system rows; } else { insert rows; }
            return 'ok';
        } catch (DmlException e) {
            return String.valueOf(e.getDmlType(0)) + '|' + e.getDmlMessage(0) + '|' + String.join(e.getDmlFieldNames(0), ',');
        }
    }
    public static String defaults() {
        SObject row = Schema.getGlobalDescribe().get('group').newSObject(null, true);
        Map<String, Object> m = row.getPopulatedFieldsAsMap();
        List<String> keys = new List<String>(m.keySet());
        keys.sort();
        List<String> parts = new List<String>();
        for (String k : keys) parts.add(k + '=' + String.valueOf(m.get(k)));
        return String.join(parts, ',');
    }
}
