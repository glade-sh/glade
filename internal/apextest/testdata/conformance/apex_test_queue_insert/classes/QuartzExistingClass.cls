@IsTest
private without sharing class QuartzExistingClass {
    @IsTest static void probe() {
        Id parentId = [SELECT Id FROM ApexClass WHERE Name = 'QuartzTarget' LIMIT 1].Id;
        List<ApexTestQueueItem> rows = new List<ApexTestQueueItem>{
            new ApexTestQueueItem(ApexClassId = parentId)
        };
        String outcome = 'SUCCESS';
        try {
            insert rows;
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0));
        }
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', outcome);
    }
}
