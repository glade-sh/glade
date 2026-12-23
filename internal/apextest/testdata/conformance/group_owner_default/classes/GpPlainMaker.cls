public without sharing class GpPlainMaker {
    public static String make() {
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < 2; i++) {
            SObject row = Schema.getGlobalDescribe().get('group').newSObject(null, true);
            row.put('Name', 'NP' + (i + 1));
            rows.add(row);
        }
        try { insert rows; return 'ok'; }
        catch (DmlException e) { return String.valueOf(e.getDmlType(0)) + '|' + e.getDmlMessage(0); }
    }
}
