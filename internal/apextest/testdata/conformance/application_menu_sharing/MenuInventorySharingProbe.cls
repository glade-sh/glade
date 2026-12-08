@IsTest
private with sharing class MenuInventorySharingProbe {
    private class InventorySharingObservationException extends Exception {}

    private static void capture(Boolean allowed) {
        Profile standard = [SELECT Id FROM Profile WHERE Name = 'Standard User' WITH SYSTEM_MODE LIMIT 1];
        String unique = 'menu.' + String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User subject = new User(Alias='fixture', Email='fixture@example.invalid', LastName='Fixture',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8',
            LanguageLocaleKey='en_US', ProfileId=standard.Id, Username=unique);
        insert as system subject;
        if (allowed) {
            PermissionSet grant = [SELECT Id FROM PermissionSet WHERE Name='MenuProbeGrant' WITH SYSTEM_MODE LIMIT 1];
            insert as system new PermissionSetAssignment(AssigneeId=subject.Id, PermissionSetId=grant.Id);
        }
        System.runAs(subject) {
            System.assertEquals(subject.Id, UserInfo.getUserId());
            List<AppMenuItem> items = [SELECT Id FROM AppMenuItem WHERE Name = 'SampleDesk' WITH SYSTEM_MODE];
            Integer count = [SELECT COUNT() FROM AppMenuItem WHERE Name = 'SampleDesk' WITH SYSTEM_MODE];
            throw new InventorySharingObservationException('OBS{' + items.size() + ';' + count + '}');
        }
    }
    @IsTest static void visibleApp() { capture(true); }
    @IsTest static void hiddenApp() { capture(false); }
}
