@IsTest
private class SynthSuEditUpTest {
    static String flags(Schema.DescribeFieldResult d) {
        return (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0');
    }
    @IsTest
    static void standardUserEditableOverReadOnlySeed() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String name = 'synthsueu.' + String.valueOf(Crypto.getRandomInteger()).replace('-', '') + '@example.test';
        User u = new User(ProfileId = p.Id, LastName = 'SynthSueu', Email = 'synthsueu@example.test', Username = name,
            Alias = 'ssueu', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        List<String> out = new List<String>();
        System.runAs(u) {
            out.add('SU.Case.AccountId=' + flags(Schema.SObjectType.Case.fields.AccountId));
        }
        System.assertEquals('SU.Case.AccountId=111', String.join(out, ';'));
    }
}
