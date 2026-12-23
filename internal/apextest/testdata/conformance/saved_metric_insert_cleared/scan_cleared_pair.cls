@IsTest private without sharing class scan_cleared_pair {
    @IsTest static void verifyInsert() {
        observe();
    }

    private static void observe() {
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < 2; i++) {
            SObject item = Schema.getGlobalDescribe().get('OrgMetricScanSummary').newSObject(null, true);
            item.put('OrgMetricId', null);
            item.clear();
            rows.add(item);
        }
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
