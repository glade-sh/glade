@IsTest(SeeAllData=true) private class Hp6LicenseAll {
    static String look(List<PermissionSet> rows) { Integer n = 0, ids = 0; for (PermissionSet p : rows) { if (p.License != null) n++; if (p.LicenseId != null) ids++; } return 'R|' + rows.size() + '|' + n + '|' + ids; }
    static void out(String s) { System.assert(false, s); }
    @IsTest static void inlineQuery() { out(look([SELECT Id, LicenseId, License.Name FROM PermissionSet])); }
    @IsTest static void dynamicQuery() { out(look(Database.query('SELECT Id, LicenseId, License.Name FROM PermissionSet'))); }
    @IsTest static void locator() { List<PermissionSet> l = new List<PermissionSet>(); Database.QueryLocatorIterator i = Database.getQueryLocator('SELECT Id, LicenseId, License.Name FROM PermissionSet').iterator(); while (i.hasNext()) l.add((PermissionSet) i.next()); out(look(l)); }
    @IsTest static void userMode() { out(look([SELECT Id, LicenseId, License.Name FROM PermissionSet WITH USER_MODE])); }
    @IsTest static void systemMode() { out(look([SELECT Id, LicenseId, License.Name FROM PermissionSet WITH SYSTEM_MODE])); }
    @IsTest static void rowLoop() { Integer n = 0, r = 0; for (PermissionSet p : [SELECT Id, License.Name FROM PermissionSet]) { r++; if (p.License != null) n++; } out('R|' + r + '|' + n); }
    @IsTest static void nameEqualsNull() { out('R|' + [SELECT Id FROM PermissionSet WHERE License.Name = null].size()); }
    @IsTest static void nameNotNull() { out('R|' + [SELECT Id FROM PermissionSet WHERE License.Name != null].size()); }
    @IsTest static void nameNotSalesforce() { out('R|' + [SELECT Id FROM PermissionSet WHERE License.Name != 'Salesforce'].size()); }
    @IsTest static void idOfLicense() { out('R|' + [SELECT Id FROM PermissionSet WHERE License.Id != null].size()); }
    @IsTest static void selectIdOfLicense() { out(look([SELECT Id, LicenseId, License.Id FROM PermissionSet])); }
    @IsTest static void ordered() { out(look([SELECT Id, LicenseId, License.Name FROM PermissionSet ORDER BY License.Name])); }
    @IsTest static void grouped() { String s = ''; for (AggregateResult r : [SELECT License.Name n, COUNT(Id) c FROM PermissionSet GROUP BY License.Name]) s += r.get('n') + '=' + r.get('c') + ';'; out('R|' + s); }
    @IsTest static void throughAssignment() { Integer n = 0, r = 0; for (PermissionSetAssignment a : [SELECT Id, PermissionSet.License.Name FROM PermissionSetAssignment]) { r++; if (a.PermissionSet.License != null) n++; } out('R|' + r + '|' + n); }
    @IsTest static void filterThroughAssignment() { out('R|' + [SELECT Id FROM PermissionSetAssignment WHERE PermissionSet.License.Name != null].size() + '|' + [SELECT Id FROM PermissionSetAssignment].size()); }
    @IsTest static void profileLicense() { Integer n = 0, r = 0; for (Profile p : [SELECT Id, UserLicense.Name FROM Profile]) { r++; if (p.UserLicense != null) n++; } out('R|' + r + '|' + n); }
    @IsTest static void licenseTables() { out('R|' + [SELECT Id FROM UserLicense].size() + '|' + [SELECT Id FROM PermissionSetLicense].size()); }
    @IsTest static void ownSet() { insert new PermissionSet(Name = 'Hp6OwnAll', Label = 'Hp6OwnAll', LicenseId = [SELECT Id FROM UserLicense WHERE Name = 'Salesforce' LIMIT 1].Id); out(look([SELECT Id, LicenseId, License.Name FROM PermissionSet WHERE Name = 'Hp6OwnAll'])); }
    @IsTest static void asOtherUser() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User u = new User(Alias = 'hp6', Email = 'hp6@example.com', LastName = 'Hp6', Username = 'hp6' + Datetime.now().getTime() + '@example.com', ProfileId = p.Id, TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        String s; System.runAs(u) { s = look([SELECT Id, LicenseId, License.Name FROM PermissionSet]); } out(s);
    }
}
