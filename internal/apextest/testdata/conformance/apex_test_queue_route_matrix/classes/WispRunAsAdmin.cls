@IsTest
private without sharing class WispRunAsAdmin {
    @IsTest static void probe() {
        Profile admin = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        User other = new User(Alias = 'wisp', Email = 'wisp@example.com', EmailEncodingKey = 'UTF-8',
            LastName = 'Wisp', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = admin.Id,
            TimeZoneSidKey = 'America/Los_Angeles', UserName = 'wisp' + DateTime.now().getTime() + '@example.com');
        String outcome = 'SUCCESS';
        System.runAs(other) {
            outcome = WispRunAsBody.run();
        }
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', outcome);
    }
}
