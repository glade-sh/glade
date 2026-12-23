@IsTest private class NpRoutesTest {
    @IsTest static void entryMap() {
        System.assertEquals(true, Schema.getGlobalDescribe().get('threatdetectionfeedback').getDescribe().fields.getMap().get('userid').getDescribe().isNamePointing());
    }
    @IsTest static void describeSObjects() {
        System.assertEquals(true, Schema.describeSObjects(new List<String>{'ThreatDetectionFeedback'})[0].fields.getMap().get('UserId').getDescribe().isNamePointing());
    }
    @IsTest static void withoutSharingHelper() {
        System.assertEquals(true, NpState.read());
    }
    @IsTest static void withSharingHelper() {
        System.assertEquals(true, NpSharedReader.read());
    }
    @IsTest static void inheritedSharingHelper() {
        System.assertEquals(true, NpInheritedReader.read());
    }
    @IsTest static void runAsSelf() {
        Boolean v;
        System.runAs(new User(Id = UserInfo.getUserId())) { v = NpState.read(); }
        System.assertEquals(true, v);
    }
    @IsTest static void runAsStandardUser() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String key = String.valueOf(Crypto.getRandomInteger()).replace('-', '');
        User u = new User(Alias = 'npstd', Email = 'np' + key + '@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Np',
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'np' + key + '@example.com.invalid');
        insert u;
        Boolean v;
        System.runAs(u) { v = NpSharedReader.read(); }
        System.assertEquals(true, v);
    }
    @IsTest static void triggerOrigin() {
        NpState.last = null;
        insert new Account(Name = 'NpTrigger');
        System.assertEquals(true, NpState.last);
    }
    @IsTest static void queueableOrigin() {
        Test.startTest();
        System.enqueueJob(new NpJob());
        Test.stopTest();
        System.assertEquals('NpQueue true', [SELECT Name FROM Account WHERE Name LIKE 'NpQueue%' LIMIT 1].Name);
    }
    @IsTest static void futureOrigin() {
        Test.startTest();
        NpState.later();
        Test.stopTest();
        System.assertEquals('NpFuture true', [SELECT Name FROM Account WHERE Name LIKE 'NpFuture%' LIMIT 1].Name);
    }
}
