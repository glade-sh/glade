@IsTest
private class SynthSuSeededFlsTest {
    static String flags(Schema.DescribeFieldResult d) {
        return (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0');
    }
    @IsTest
    static void standardUserSeededFlsUnderRunAs() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String name = 'synthsusf.' + String.valueOf(Crypto.getRandomInteger()).replace('-', '') + '@example.test';
        User u = new User(ProfileId = p.Id, LastName = 'SynthSusf', Email = 'synthsusf@example.test', Username = name,
            Alias = 'ssusf', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        List<String> out = new List<String>();
        System.runAs(u) {
            out.add('SU.Account.Phone=' + flags(Schema.SObjectType.Account.fields.Phone));
            out.add('SU.Case.Subject=' + flags(Schema.SObjectType.Case.fields.Subject));
            out.add('SU.Lead.Title=' + flags(Schema.SObjectType.Lead.fields.Title));
        }
        System.assertEquals('SU.Account.Phone=111;SU.Case.Subject=100;SU.Lead.Title=111', String.join(out, ';'));
    }
}
