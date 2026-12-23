@IsTest private without sharing class scan_cleared_value {
    @IsTest static void verifyInsert() {
        observe();
    }

    private static void observe() {
        SObject item = Schema.getGlobalDescribe().get('OrgMetricScanSummary').newSObject(null, true);
        item.put('OrgMetricId', UserInfo.getUserId());
        item.clear();
        List<SObject> rows = new List<SObject>{item};
        String observed = 'success';
        try {
            insert rows;
        } catch (DmlException problem) {
            observed = String.valueOf(problem.getDmlType(0));
        }
        System.debug('OBS ' + observed);
        System.assertEquals('Internal Salesforce Error', observed);
    }
}
