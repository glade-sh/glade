public inherited sharing class LoadedDefaultInheritedWriter {
    public static String attempt(List<SObject> rows) {
        try {
            insert rows;
            return 'saved';
        } catch (DmlException error) {
            return String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
        }
    }

    public static String insertLoaded(String objectName, Integer count) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(objectName.toLowerCase());
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < count; i++) {
            SObject row = token.newSObject(null, true);
            if (objectName == 'Order') {
                row.put('EffectiveDate', Date.newInstance(2026, 1, 1));
                row.put('Status', 'Draft');
            }
            rows.add(row);
        }
        return attempt(rows);
    }
}
