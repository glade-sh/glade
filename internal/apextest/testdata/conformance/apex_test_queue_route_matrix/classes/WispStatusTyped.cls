@IsTest
private without sharing class WispStatusTyped {
    @IsTest static void probe() {
        SObject entry = new ApexTestQueueItem();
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
