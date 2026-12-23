@IsTest public with sharing class SharingWriter {
    public static String observeInsert() {
        SObject metric = Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
        List<SObject> rows = new List<SObject>{metric};
        try {
            insert rows;
            return 'success';
        } catch (DmlException failure) {
            return String.valueOf(failure.getDmlType(0));
        }
    }
}
