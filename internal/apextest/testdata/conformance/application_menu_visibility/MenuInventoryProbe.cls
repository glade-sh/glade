@IsTest
private class MenuInventoryProbe {
    private class InventoryObservationException extends Exception {}

    private static String projection(List<AppMenuItem> rows) {
        List<String> matches = new List<String>();
        for (AppMenuItem item : rows) {
            if (item.Label == 'Sample Desk' || item.Name == 'SampleDesk') {
                matches.add(item.Name + '|' + item.Label + '|' + item.Type);
            }
        }
        matches.sort();
        return matches.isEmpty() ? 'absent' : String.join(matches, ',');
    }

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
            List<AppMenuItem> allRows = [SELECT Id,Name,Label,Type,ApplicationId FROM AppMenuItem WITH SYSTEM_MODE];
            List<AppMenuItem> narrowRows = [SELECT Name,Label,Type FROM AppMenuItem WITH SYSTEM_MODE];
            List<AppMenuItem> filtered = [SELECT Name,Label,Type FROM AppMenuItem WHERE Type != 'ConnectedApplication' WITH SYSTEM_MODE];
            throw new InventoryObservationException('OBS{' + projection(allRows) + ';' + projection(narrowRows) + ';' + projection(filtered) + '}');
        }
    }
    @IsTest static void visibleApp() { capture(true); }
    @IsTest static void hiddenApp() { capture(false); }
}
