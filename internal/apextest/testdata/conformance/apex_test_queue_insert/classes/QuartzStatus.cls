@IsTest
private without sharing class QuartzStatus {
    @IsTest static void probe() {
        SObject entry = ApexTestQueueItem.SObjectType.newSObject(null, true);
        entry.put('ApexClassId', null);
        entry.put('Status', 'Completed');
        List<SObject> rows = new List<SObject>{entry};
        String outcome = 'SUCCESS';
        try {
            insert as system rows;
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0));
        }
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', outcome);
    }
}
