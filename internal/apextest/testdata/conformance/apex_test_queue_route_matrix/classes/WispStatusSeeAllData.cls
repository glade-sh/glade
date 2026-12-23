@IsTest(SeeAllData=true)
private without sharing class WispStatusSeeAllData {
    @IsTest static void probe() {
        SObject entry = ApexTestQueueItem.SObjectType.newSObject(null, true);
        String outcome;
        try {
            entry.put('Status', 'Completed');
            outcome = 'PUT=' + String.valueOf(entry.get('Status'));
        } catch (SObjectException error) {
            outcome = 'EXC ' + error.getMessage();
        }
        System.assertEquals('EXC Field Status is not editable', outcome);
    }
}
