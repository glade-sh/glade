@IsTest
private class SynthDeployedProfileFlsTest {
    static User synthUser(String profileName, Integer i) {
        Profile p = [SELECT Id FROM Profile WHERE Name = :profileName LIMIT 1];
        String name = 'synthdpf' + i + '.' + String.valueOf(Crypto.getRandomInteger()).replace('-', '') + '@example.test';
        User u = new User(ProfileId = p.Id, LastName = 'SynthDpf' + i, Email = 'synthdpf' + i + '@example.test', Username = name,
            Alias = 'sdpf' + i, TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        return u;
    }
    static String flags(Schema.DescribeFieldResult d) {
        return (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0');
    }
    @IsTest
    static void deployedProfileFlsUnderRunAs() {
        List<String> out = new List<String>();
        System.runAs(synthUser('Contract Manager', 1)) {
            out.add('CM.Account.Phone=' + flags(Schema.SObjectType.Account.fields.Phone));
        }
        System.runAs(synthUser('Marketing User', 2)) {
            out.add('MU.Contact.Title=' + flags(Schema.SObjectType.Contact.fields.Title));
        }
        System.runAs(synthUser('Standard User', 3)) {
            out.add('SU.Account.Fax=' + flags(Schema.SObjectType.Account.fields.Fax));
        }
        System.assertEquals('CM.Account.Phone=111;MU.Contact.Title=111;SU.Account.Fax=111', String.join(out, ';'));
    }
}
