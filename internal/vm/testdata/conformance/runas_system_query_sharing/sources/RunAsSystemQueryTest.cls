@IsTest private without sharing class RunAsSystemQueryTest {
    @IsTest static void observe() {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1];
        User actor = new User(Alias='rastest', Email='runas@example.invalid', LastName='RunAsProbe',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='America/Los_Angeles', ProfileId=profile.Id,
            Username='runasprobe.' + UserInfo.getOrganizationId() + '@example.invalid');
        insert as system actor;
        PermissionSet access = [SELECT Id FROM PermissionSet WHERE Name='CaptureRead'];
        insert as system new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetId=access.Id);
        System.runAs(new User(Id=UserInfo.getUserId())) {
            insert as system new List<CapturePrivate__c>{
                new CapturePrivate__c(Name='A hidden'),
                new CapturePrivate__c(Name='B visible', OwnerId=actor.Id)
            };
        }
        Map<String,Object> result = new Map<String,Object>();
        System.runAs(actor) {
            result.put('direct', [SELECT COUNT() FROM CapturePrivate__c WITH SYSTEM_MODE]);
            result.put('helper', RunAsSystemQueryWithout.observe(actor));
        }
        System.assert(false, 'OBS|' + JSON.serialize(result));
    }
}
