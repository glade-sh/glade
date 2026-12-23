@IsTest private without sharing class metric_options {
    @IsTest static void verifyInsert() {
        observe();
    }

    private static void observe() {
        SObject item = Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
        Database.DMLOptions options = new Database.DMLOptions();
        options.DuplicateRuleHeader.allowSave = true;
        item.setOptions(options);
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
