@IsTest
private without sharing class QuartzAfterBlank {
    @IsTest static void probe() {
        List<ApexTestQueueItem> rows = new List<ApexTestQueueItem>{
            new ApexTestQueueItem(),
            new ApexTestQueueItem(ApexClassId = null)
        };
        String outcome = 'SUCCESS';
        try {
            insert rows;
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0)) + '@' + String.valueOf(error.getDmlIndex(0));
        }
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@1', outcome);
    }
}
