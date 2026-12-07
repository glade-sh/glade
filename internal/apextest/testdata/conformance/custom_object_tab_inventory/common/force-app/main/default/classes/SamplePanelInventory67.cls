@IsTest
private class SamplePanelInventory67 {
    @IsTest static void granted() { observe(true); }
    @IsTest static void ungranted() { observe(false); }

    private static void observe(Boolean granted) {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1];
        String uniqueName = EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid';
        User subject = new User(Alias = 'sample', Email = 'sample@example.invalid',
            LastName = 'Inventory', Username = uniqueName, ProfileId = profile.Id,
            TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US',
            EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert subject;
        Set<String> names = new Set<String>{'SamplePanelAccess'};
        if (granted) names.add('SamplePanelTab');
        List<PermissionSetAssignment> assignments = new List<PermissionSetAssignment>();
        for (PermissionSet permission : [SELECT Id FROM PermissionSet WHERE Name IN :names]) {
            assignments.add(new PermissionSetAssignment(AssigneeId = subject.Id, PermissionSetId = permission.Id));
        }
        System.assertEquals(names.size(), assignments.size());
        insert assignments;
        System.runAs(subject) {
            List<TabDefinition> rows = [SELECT Name,Label FROM TabDefinition WITH SYSTEM_MODE ORDER BY Label];
            System.debug(LoggingLevel.ERROR, 'PANELCOUNT|' + rows.size());
            for (TabDefinition row : rows) {
                System.debug(LoggingLevel.ERROR, 'PANELROW|' + JSON.serialize(new List<String>{row.Name,row.Label}));
            }
            new SharingQueries().observe();
        }
    }

    private with sharing class SharingQueries {
        void observe() {
            List<TabDefinition> tabs = [
                SELECT IsCustom, SobjectName FROM TabDefinition
                WHERE Name = 'SamplePanel__c' WITH SYSTEM_MODE
            ];
            Integer count = [
                SELECT COUNT() FROM TabDefinition
                WHERE Name = 'SamplePanel__c' WITH SYSTEM_MODE
            ];
            List<TabDefinition> customTabs = [
                SELECT Name FROM TabDefinition
                WHERE Name = 'SamplePanel__c' AND IsCustom = true WITH SYSTEM_MODE
            ];
            List<Object> fields = new List<Object>();
            for (TabDefinition tab : tabs) {
                fields.add(new List<Object>{tab.IsCustom, tab.SobjectName});
            }
            System.debug(LoggingLevel.ERROR, 'PANELDETAIL|' +
                JSON.serialize(new List<Object>{tabs.size(), count, fields, customTabs.size()}));
        }
    }
}
