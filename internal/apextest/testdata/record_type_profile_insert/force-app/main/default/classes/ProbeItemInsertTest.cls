@IsTest
private class ProbeItemInsertTest {
    private static Id describedType(Boolean assigned) {
        Schema.RecordTypeInfo info = ProbeItem__c.SObjectType.getDescribe()
            .getRecordTypeInfosByDeveloperName().get('Probe');
        System.assertEquals(false, info.isMaster());
        System.assert(info.isActive());
        System.assertEquals(assigned, info.isAvailable());
        RecordType metadata = [
            SELECT Id, IsActive FROM RecordType
            WHERE SobjectType = 'ProbeItem__c' AND DeveloperName = 'Probe'
        ];
        System.assert(metadata.IsActive);
        System.assertEquals(metadata.Id, info.getRecordTypeId());
        return info.getRecordTypeId();
    }

    private static void exercise(Boolean assigned, Boolean partial) {
        Id typeId = describedType(assigned);
        ProbeItem__c item = new ProbeItem__c(Name = 'Example', RecordTypeId = typeId);
        if (partial) {
            Database.SaveResult result = Database.insert(item, false);
            System.assertEquals(assigned, result.isSuccess());
            if (!assigned) {
                System.assertEquals(1, result.getErrors().size());
                System.assertEquals(StatusCode.INVALID_CROSS_REFERENCE_KEY, result.getErrors()[0].getStatusCode());
                System.assertEquals(new List<String>{'RecordTypeId'}, result.getErrors()[0].getFields());
            }
        } else {
            try {
                insert item;
                System.assert(assigned, 'Unassigned insert succeeded');
            } catch (DmlException ex) {
                System.assert(!assigned, 'Assigned insert failed: ' + ex.getDmlStatusCode(0));
                System.assertEquals('INVALID_CROSS_REFERENCE_KEY', ex.getDmlStatusCode(0));
                System.assertEquals(new List<String>{'RecordTypeId'}, ex.getDmlFieldNames(0));
            }
        }
        if (assigned) {
            ProbeItem__c saved = [SELECT RecordTypeId FROM ProbeItem__c WHERE Id = :item.Id];
            System.assertEquals(typeId, saved.RecordTypeId);
        } else {
            System.assertEquals(0, [SELECT COUNT() FROM ProbeItem__c]);
        }
    }

    private static void checkUsers(Boolean partial) {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User u = new User(ProfileId = profile.Id, Alias = 'probe', LastName = 'Probe',
            Username = 'probe.' + System.currentTimeMillis() + '@example.invalid',
            Email = 'probe@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US',
            EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        exercise(false, partial);
        System.runAs(u) {
            System.assertEquals(u.Id, UserInfo.getUserId());
            exercise(true, partial);
        }
    }

    @IsTest static void statementInsert() { checkUsers(false); }
    @IsTest static void databaseInsert() { checkUsers(true); }
}
