@IsTest
private class SynthReseedEdgeTest {
    static String flags(Schema.DescribeFieldResult d) {
        return (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0');
    }
    @IsTest
    static void reseedEdgesUnderRunAs() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String name = 'synthrse.' + String.valueOf(Crypto.getRandomInteger()).replace('-', '') + '@example.test';
        User u = new User(ProfileId = p.Id, LastName = 'SynthRse', Email = 'synthrse@example.test', Username = name,
            Alias = 'srse', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        List<String> out = new List<String>();
        out.add('SA.Contact.Title=' + flags(Schema.SObjectType.Contact.fields.Title));
        System.runAs(u) {
            out.add('SU.Contact.Fax=' + flags(Schema.SObjectType.Contact.fields.Fax));
            out.add('SU.Contact.HomePhone=' + flags(Schema.SObjectType.Contact.fields.HomePhone));
            out.add('SU.Contact.Phone=' + flags(Schema.SObjectType.Contact.fields.Phone));
            out.add('SU.Product2.Family=' + flags(Schema.SObjectType.Product2.fields.Family));
            out.add('SU.Product2.ProductCode=' + flags(Schema.SObjectType.Product2.fields.ProductCode));
        }
        System.assertEquals('SA.Contact.Title=111;SU.Contact.Fax=000;SU.Contact.HomePhone=000;SU.Contact.Phone=111;SU.Product2.Family=111;SU.Product2.ProductCode=111', String.join(out, ';'));
    }
}
