@IsTest
private class SynthAdmDeniedMatrixTest {
    static String flags(Schema.DescribeFieldResult d) {
        return (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0');
    }
    static String rows() {
        List<String> flags = new List<String>();
        for (FieldPermissions r : [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
                WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'System Administrator' AND Field = 'Contact.Title']) {
            flags.add((r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
        }
        flags.sort();
        return flags.size() + '|' + String.join(flags, ',');
    }
    @IsTest
    static void deniedAcrossRoutes() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        String name = 'synthadm.' + String.valueOf(Crypto.getRandomInteger()).replace('-', '') + '@example.test';
        User u = new User(ProfileId = p.Id, LastName = 'SynthAdm', Email = 'synthadm@example.test', Username = name,
            Alias = 'sadm', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        List<String> out = new List<String>();
        out.add('T=' + flags(Schema.SObjectType.Contact.fields.Title));
        out.add('D=' + flags(Schema.getGlobalDescribe().get('Contact').getDescribe().fields.getMap().get('Title').getDescribe()));
        out.add('F=' + flags(Schema.SObjectType.Contact.fields.Fax));
        out.add('ROWS=' + rows());
        System.runAs(u) {
            out.add('RA.T=' + flags(Schema.SObjectType.Contact.fields.Title));
            out.add('RA.F=' + flags(Schema.SObjectType.Contact.fields.Fax));
        }
        System.assertEquals('T=000;D=000;F=111;ROWS=1|11;RA.T=000;RA.F=111', String.join(out, ';'));
    }
}
