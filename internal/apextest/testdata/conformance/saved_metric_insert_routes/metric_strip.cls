@IsTest private without sharing class metric_strip {
    @IsTest static void verifyInsert() {
        observe();
    }

    private static void observe() {
        SObject item = Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
        List<SObject> originals = new List<SObject>{item};
        List<SObject> safeRows = Security.stripInaccessible(AccessType.CREATABLE, originals).getRecords();
        List<SObject> rows = new List<SObject>{safeRows[0]};
        String observed = 'success';
        try {
            insert rows;
        } catch (DmlException problem) {
            observed = String.valueOf(problem.getDmlType(0));
        }
        System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', observed);
    }
}
