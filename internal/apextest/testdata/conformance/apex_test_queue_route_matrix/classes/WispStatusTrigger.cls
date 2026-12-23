@IsTest
private without sharing class WispStatusTrigger {
    @IsTest static void probe() {
        insert new Account(Name = 'Wisp');
        System.assertEquals('EXC Field Status is not editable', WispState.obs);
    }
}
