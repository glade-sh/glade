@IsTest(SeeAllData=false)
private without sharing class LunarHollowGroup {
    @TestSetup
    static void prepare() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' WITH SYSTEM_MODE];
        User actor = new User(
            Alias = 'orbitr', LastName = 'OrbitReader', ProfileId = p.Id,
            Email = 'orbit@example.invalid', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US',
            LocaleSidKey = 'en_US', TimeZoneSidKey = 'GMT',
            Username = 'lunarhollowgroup.' + UserInfo.getOrganizationId() + '.' + System.now().getTime() + '@example.invalid'
        );
        insert as system actor;
        PermissionSet accessSet = [SELECT Id FROM PermissionSet WHERE Name = 'OrbitAccess' WITH SYSTEM_MODE];
        insert as system new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = accessSet.Id);
        PermissionSetGroup bundle = [SELECT Id, Status FROM PermissionSetGroup WHERE DeveloperName = 'LunarHollowBundle' WITH SYSTEM_MODE];
        if (bundle.Status != 'Updated') {
            Test.calculatePermissionSetGroup(bundle.Id);
        }
        insert as system new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetGroupId = bundle.Id);
    }

    private static Map<String, Object> keyShape(SObject record) {
        Map<String, Object> fields = record.getPopulatedFieldsAsMap();
        Map<String, Object> shape = new Map<String, Object>();
        for (String key : fields.keySet()) {
            Object part = fields.get(key);
            if (part instanceof SObject) {
                shape.put(key, keyShape((SObject)part));
            } else {
                shape.put(key, 1);
            }
        }
        return shape;
    }

    @IsTest static void observe() {
        User reader = [SELECT Id FROM User WHERE LastName = 'OrbitReader' WITH SYSTEM_MODE];
        OrbitCard__c card = new OrbitCard__c(Name = 'Card', Note__c = 'blue', OwnerId = reader.Id);
        insert as system card;
        Task taskRow = new Task(Subject = 'Read card', WhatId = card.Id, OwnerId = reader.Id);
        insert as system taskRow;
        Id taskKey = taskRow.Id;
        System.runAs(reader) {
            List<SObject> rows = Database.query('SELECT Id, TYPEOF What WHEN OrbitCard__c THEN Note__c END FROM Task WHERE Id = :taskKey WITH USER_MODE');
            String value = 'n=' + rows.size();
            if (rows.size() == 1) {
                SObject entry = rows[0];
                SObject target = entry.getSObject('What');
                value += ' task=' + String.join(new List<String>(entry.getPopulatedFieldsAsMap().keySet()), ',');
                if (target != null) {
                    value += ' what=' + String.join(new List<String>(target.getPopulatedFieldsAsMap().keySet()), ',');
                }
                value += ' json=' + JSON.serialize(keyShape(entry));
            }
            System.debug('OBS ' + value);
            System.assertEquals('n=1 task=Id,WhatId,What what=Id,Note__c json={"What":{"Note__c":1,"Id":1},"WhatId":1,"Id":1}', value);
        }
    }
}
