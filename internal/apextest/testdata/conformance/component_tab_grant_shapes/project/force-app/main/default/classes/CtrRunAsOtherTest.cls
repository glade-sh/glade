@IsTest private class CtrRunAsOtherTest {
    @IsTest static void probe() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        String key = String.valueOf(Crypto.getRandomInteger()).replace('-', '');
        User u = new User(Alias = 'ctr', Email = 'ctr' + key + '@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Ctr',
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'ctr' + key + '@example.com');
        insert u;
        String value;
        System.runAs(u) { value = CtrHelper.obs(); }
        System.assertEquals('rly=0 other=0', value, 'OBS runAsOtherUser');
    }
}
