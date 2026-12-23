@IsTest private without sharing class metric_bulk_clone {
    @IsTest static void verifyInsert() {
        observe();
    }

    private static void observe() {
        SObject item = Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
        List<SObject> originals = new List<SObject>{item};
        List<SObject> rows = originals.deepClone();
        String observed = 'success';
        try {
            insert rows;
        } catch (DmlException problem) {
            observed = String.valueOf(problem.getDmlType(0));
        }
        System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', observed);
    }
}
