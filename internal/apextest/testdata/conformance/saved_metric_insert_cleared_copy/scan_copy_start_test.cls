@IsTest private without sharing class scan_copy_start_test {
    @IsTest static void verifyInsert() {
        Test.startTest();
        observe();
        Test.stopTest();
    }

    private static void observe() {
        SObject item = Schema.getGlobalDescribe().get('OrgMetricScanSummary').newSObject(null, true);
        item.put('OrgMetricId', null);
        item.clear();
        List<SObject> rows = new List<SObject>{item}.deepClone();
        String observed = 'success';
        try {
            insert rows;
        } catch (DmlException problem) {
            observed = String.valueOf(problem.getDmlType(0));
        }
        System.debug('OBS ' + observed);
        // HEAD: the insert raises System.UnexpectedException, so this line
        // is never reached.
        System.assertEquals('uncaught System.UnexpectedException', observed);
    }
}
