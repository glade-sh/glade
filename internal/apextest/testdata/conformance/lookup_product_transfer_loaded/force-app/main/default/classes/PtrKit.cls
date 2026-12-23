public without sharing class PtrKit {
    public static SObject loaded() {
        SObject r = Schema.getGlobalDescribe().get('producttransfer').newSObject(null, true);
        r.put('QuantitySent', 1);
        return r;
    }
    public static List<SObject> loadedRows(Integer n) {
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < n; i++) {
            rows.add(loaded());
        }
        return rows;
    }
    public static String err(Exception e) {
        if (e instanceof DmlException) {
            DmlException d = (DmlException) e;
            return 'D:' + String.valueOf(d.getDmlType(0)) + ':' + String.join(d.getDmlFieldNames(0), ',');
        }
        return 'E:' + e.getTypeName() + ':' + e.getMessage().left(60);
    }
    public static String ins(List<SObject> rows) {
        try {
            insert rows;
            return 'ok';
        } catch (Exception e) {
            return err(e);
        }
    }
    public static String one(SObject row) {
        return ins(new List<SObject>{row});
    }
    public static String saveResults(List<Database.SaveResult> results) {
        List<String> parts = new List<String>();
        for (Database.SaveResult r : results) {
            if (r.isSuccess()) {
                parts.add('ok');
            } else {
                Database.Error e = r.getErrors()[0];
                parts.add('F:' + String.valueOf(e.getStatusCode()) + ':' + String.join(e.getFields(), ','));
            }
        }
        return String.join(parts, '/');
    }
}
