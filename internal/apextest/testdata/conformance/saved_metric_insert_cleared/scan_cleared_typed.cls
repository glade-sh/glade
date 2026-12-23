@IsTest private without sharing class scan_cleared_typed {
    @IsTest static void verifyInsert() {
        observe();
    }

    private static void observe() {
        OrgMetricScanSummary item = (OrgMetricScanSummary) Schema.getGlobalDescribe().get('OrgMetricScanSummary').newSObject(null, true);
        item.OrgMetricId = null;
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
