public without sharing class SgGive {
    // ps:<set>, psg:<group>; x in front: ended yesterday
    public static User make(String profile, List<String> grants) {
        User u = new User(LastName = 'sg', Alias = 'sg', Email = 'sg@example.invalid', Username = 'sg' + Crypto.getRandomLong() + '@example.invalid', ProfileId = [SELECT Id FROM Profile WHERE Name = :profile].Id, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'); insert u;
        for (String g : grants) { PermissionSetAssignment p = new PermissionSetAssignment(AssigneeId = u.Id); if (g.startsWith('x')) p.ExpirationDate = Datetime.now().addDays(-1); String n = g.substringAfter(':'); if (g.contains('ps:')) p.PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :n].Id; else { p.PermissionSetGroupId = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = :n].Id; Test.calculatePermissionSetGroup(p.PermissionSetGroupId); } insert p; }
        return u;
    }
}
