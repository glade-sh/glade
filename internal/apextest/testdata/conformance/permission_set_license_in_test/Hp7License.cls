@IsTest private class Hp7License {
    static void out(String s) { System.assert(false, 'R|' + s); }
    @IsTest static void notEquals() { out('' + [SELECT Id FROM PermissionSet WHERE NOT (License.Name = 'Salesforce')].size()); }
    @IsTest static void notNotNull() { out('' + [SELECT Id FROM PermissionSet WHERE NOT (License.Name != null)].size()); }
    @IsTest static void likeAny() { out('' + [SELECT Id FROM PermissionSet WHERE License.Name LIKE '%'].size()); }
    @IsTest static void notLike() { out('' + [SELECT Id FROM PermissionSet WHERE (NOT License.Name LIKE 'Sales%')].size()); }
    @IsTest static void inList() { out('' + [SELECT Id FROM PermissionSet WHERE License.Name IN ('Salesforce', 'Chatter Free')].size()); }
    @IsTest static void notInList() { out('' + [SELECT Id FROM PermissionSet WHERE License.Name NOT IN ('Salesforce')].size()); }
    @IsTest static void orOther() { out('' + [SELECT Id FROM PermissionSet WHERE License.Name = 'Salesforce' OR LicenseId != null].size()); }
    @IsTest static void andOther() { out('' + [SELECT Id FROM PermissionSet WHERE License.Name != 'Salesforce' AND LicenseId != null].size()); }
    @IsTest static void counted() { out('' + [SELECT COUNT() FROM PermissionSet WHERE License.Name != 'Salesforce']); }
    @IsTest static void innerQuery() { out('' + [SELECT Id FROM PermissionSet WHERE Id IN (SELECT PermissionSetId FROM PermissionSetAssignment WHERE PermissionSet.License.Name != null)].size() + '|' + [SELECT Id FROM PermissionSet WHERE Id IN (SELECT PermissionSetId FROM PermissionSetAssignment)].size()); }
    @IsTest static void childRows() { Integer r = 0, n = 0; for (PermissionSet p : [SELECT Id, (SELECT Id, PermissionSet.License.Name FROM Assignments) FROM PermissionSet]) for (PermissionSetAssignment a : p.Assignments) { r++; if (a.PermissionSet.License != null) n++; } out(r + '|' + n); }
    @IsTest static void throughAssignmentNot() { out('' + [SELECT Id FROM PermissionSetAssignment WHERE PermissionSet.License.Name != 'Salesforce'].size() + '|' + [SELECT Id FROM PermissionSetAssignment].size()); }
    @future static void later() { Integer r = 0, n = 0; for (PermissionSet p : [SELECT Id, License.Name FROM PermissionSet]) { r++; if (p.License != null) n++; } insert new Account(Name = r + '|' + n); }
    @IsTest static void inFuture() { Test.startTest(); later(); Test.stopTest(); out([SELECT Name FROM Account].Name); }
    @IsTest static void inHelper() { out(Hp7Helper.look()); }
}
