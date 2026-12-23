@IsTest
private class SynthRunAsFlsTest {
    @IsTest
    static void probe() {
        List<String> names = new List<String>{'System Administrator', 'Standard User', 'Contract Manager', 'Marketing User', 'Solution Manager', 'Standard Platform User', 'Force.com - App Subscription User', 'Chatter Free User', 'Minimum Access - Salesforce', 'Read Only'};
        List<String> out = new List<String>();
        Integer i = 0;
        for (String n : names) {
            List<Profile> ps = [SELECT Id FROM Profile WHERE Name = :n LIMIT 1];
            if (ps.isEmpty()) { out.add(n + '=noprofile'); continue; }
            i++;
            String u0 = 'synthrunas' + i + '.' + String.valueOf(Crypto.getRandomInteger()).replace('-', '') + '@example.test';
            User u = new User(ProfileId = ps[0].Id, LastName = 'Synth' + i, Email = 'synth' + i + '@example.test', Username = u0, Alias = 'syn' + i,
                TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
            Database.SaveResult sr = Database.insert(u, false);
            if (!sr.isSuccess()) { out.add(n + '=insertfail:' + sr.getErrors()[0].getStatusCode()); continue; }
            System.runAs(u) {
                List<String> parts = new List<String>();
                for (String f : new List<String>{'Phone', 'CleanStatus', 'Fax', 'Rating', 'SynthNote__c', 'Name', 'Description', 'Tradestyle'}) {
                    Schema.DescribeFieldResult d = Schema.SObjectType.Account.fields.getMap().get(f).getDescribe();
                    parts.add(f + ':' + (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0'));
                }
                for (String f : new List<String>{'Email', 'Title', 'Birthdate', 'LastName', 'CleanStatus'}) {
                    Schema.DescribeFieldResult d = Schema.SObjectType.Contact.fields.getMap().get(f).getDescribe();
                    parts.add('Contact.' + f + ':' + (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0'));
                }
                out.add(n + '=' + String.join(parts, ','));
            }
        }
        System.assert(false, 'RUNAS|' + String.join(out, ';'));
    }
}
