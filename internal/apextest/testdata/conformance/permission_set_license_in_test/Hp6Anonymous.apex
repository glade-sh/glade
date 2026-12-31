Integer n = 0, ids = 0, r = 0; for (PermissionSet p : [SELECT Id, LicenseId, License.Name FROM PermissionSet]) { r++; if (p.License != null) n++; if (p.LicenseId != null) ids++; }
Integer d = 0; for (PermissionSet p : (List<PermissionSet>) Database.query('SELECT Id, License.Name FROM PermissionSet')) if (p.License != null) d++;
System.assert(false, 'R|' + r + '|' + n + '|' + ids + '|dynamic ' + d + '|named ' + [SELECT Id FROM PermissionSet WHERE License.Name != null].size() + '|Salesforce ' + [SELECT Id FROM PermissionSet WHERE License.Name = 'Salesforce'].size());
