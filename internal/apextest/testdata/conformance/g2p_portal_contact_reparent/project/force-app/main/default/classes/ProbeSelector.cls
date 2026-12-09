public with sharing class ProbeSelector {
    public static Integer seq = 0;
    public static String uniqueName(String prefix) {
        seq++;
        return prefix + seq + '.' + Math.abs(Crypto.getRandomInteger()) + '@example.com';
    }
    public static User newUser(String alias, Id profileId, Id roleId, Id contactId) {
        return new User(Alias = alias, Email = alias + '@example.com', EmailEncodingKey = 'UTF-8', LastName = alias,
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles',
            ProfileId = profileId, UserRoleId = roleId, ContactId = contactId, UserName = uniqueName(alias));
    }
    public static Id profileId(String name) {
        return [SELECT Id FROM Profile WHERE Name = :name LIMIT 1].Id;
    }
    // Shares and record access, read in system context.
    public static List<String> visibleAccounts() {
        List<String> out = new List<String>();
        for (Account a : [SELECT Name FROM Account ORDER BY Name]) out.add(a.Name);
        return out;
    }
    public static List<String> visibleContacts() {
        List<String> out = new List<String>();
        for (Contact c : [SELECT LastName FROM Contact ORDER BY LastName]) out.add(c.LastName);
        return out;
    }
}
