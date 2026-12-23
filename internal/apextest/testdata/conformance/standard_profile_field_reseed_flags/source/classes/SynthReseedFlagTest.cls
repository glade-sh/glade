@IsTest
private class SynthReseedFlagTest {
    static String flags(Schema.DescribeFieldResult d) {
        return (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0');
    }
    @IsTest
    static void reseedFlagsUnderRunAs() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String name = 'synthrsf.' + String.valueOf(Crypto.getRandomInteger()).replace('-', '') + '@example.test';
        User u = new User(ProfileId = p.Id, LastName = 'SynthRsf', Email = 'synthrsf@example.test', Username = name,
            Alias = 'srsf', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        List<String> out = new List<String>();
        out.add('SA.Contact.Title=' + flags(Schema.SObjectType.Contact.fields.Title));
        out.add('SA.Contact.Fax=' + flags(Schema.SObjectType.Contact.fields.Fax));
        out.add('SA.Product2.Family=' + flags(Schema.SObjectType.Product2.fields.Family));
        System.runAs(u) {
            out.add('SU.Contact.Title=' + flags(Schema.SObjectType.Contact.fields.Title));
            out.add('SU.Product2.Description=' + flags(Schema.SObjectType.Product2.fields.Description));
            out.add('SU.Product2.Family=' + flags(Schema.SObjectType.Product2.fields.Family));
            out.add('SU.Product2.StockKeepingUnit=' + flags(Schema.SObjectType.Product2.fields.StockKeepingUnit));
            out.add('SU.Product2.Name=' + flags(Schema.SObjectType.Product2.fields.Name));
        }
        System.assertEquals('SA.Contact.Title=000;SA.Contact.Fax=111;SA.Product2.Family=111;SU.Contact.Title=111;SU.Product2.Description=000;SU.Product2.Family=000;SU.Product2.StockKeepingUnit=000;SU.Product2.Name=111', String.join(out, ';'));
    }
}
