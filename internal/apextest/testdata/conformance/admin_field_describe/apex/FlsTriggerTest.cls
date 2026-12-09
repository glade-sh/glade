@IsTest
private class FlsTriggerAPIVERTest {
    @IsTest static void observe() {
        insert new CapObj__c(Name = 'Trigger APIVER', Required__c = 'required');
        System.assertEquals('capture', FlsTriggerHelperAPIVER.flags, 'T041|' + FlsTriggerHelperAPIVER.flags);
    }
}
