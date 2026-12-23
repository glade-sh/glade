@IsTest private without sharing class metric_test_setup {
    @TestSetup static void prepare() {
        observe();
    }

    @IsTest static void verifySetup() {
        System.assertEquals(0, Database.countQuery('SELECT COUNT() FROM OrgMetric'));
    }

    private static void observe() {
        SObject item = Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
        List<SObject> rows = new List<SObject>{item};
        String observed = 'success';
        try {
            insert rows;
        } catch (DmlException problem) {
            observed = String.valueOf(problem.getDmlType(0));
        }
        System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', observed);
    }
}
