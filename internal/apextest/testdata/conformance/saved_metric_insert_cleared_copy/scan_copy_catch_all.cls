@IsTest private without sharing class scan_copy_catch_all {
    @IsTest static void verifyInsert() {
        observe();
    }

    private static void observe() {
        SObject item = Schema.getGlobalDescribe().get('OrgMetricScanSummary').newSObject(null, true);
        item.put('OrgMetricId', null);
        item.clear();
        List<SObject> rows = new List<SObject>{item}.deepClone();
        String observed = 'success';
        try {
            insert rows;
        } catch (Exception problem) {
            observed = problem.getTypeName() + ': ' + problem.getMessage();
        }
        System.debug('OBS ' + observed);
        // HEAD: the insert raises an uncatchable System.UnexpectedException,
        // so this line is never reached.
        System.assertEquals('uncaught System.UnexpectedException', observed);
    }
}
