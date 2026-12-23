List<Profile> sus = [SELECT Id, UserLicense.Name FROM Profile WHERE Name = 'Standard User' ORDER BY Id];
List<Profile> sas = [SELECT Id FROM Profile WHERE Name = 'System Administrator'];
Id runAsProfile = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
List<String> lic = new List<String>();
for (Profile p : sus) lic.add((p.Id == runAsProfile ? 'D:' : 'O:') + p.UserLicense.Name);
List<String> out = new List<String>{'SUPROFILES|' + sus.size() + '|' + String.join(lic, ','), 'SAPROFILES|' + sas.size()};
List<String> suFields = new List<String>{'Contact.Fax', 'Contact.HomePhone', 'Contact.Phone', 'Contact.Title',
    'Product2.Description', 'Product2.DisplayUrl', 'Product2.ExternalDataSourceId', 'Product2.ExternalId',
    'Product2.Family', 'Product2.ProductCode', 'Product2.QuantityUnitOfMeasure', 'Product2.StockKeepingUnit'};
for (String f : suFields) {
    List<String> flags = new List<String>();
    for (FieldPermissions r : [SELECT Parent.ProfileId, PermissionsRead, PermissionsEdit FROM FieldPermissions
            WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'Standard User' AND Field = :f]) {
        flags.add((r.Parent.ProfileId == runAsProfile ? 'D' : 'O') + (r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
    }
    flags.sort();
    out.add('SU.' + f + '|' + flags.size() + '|' + String.join(flags, ','));
}
for (String f : new List<String>{'Contact.Title', 'Contact.Fax', 'Product2.Family'}) {
    List<String> flags = new List<String>();
    for (FieldPermissions r : [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
            WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'System Administrator' AND Field = :f]) {
        flags.add((r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
    }
    flags.sort();
    out.add('SA.' + f + '|' + flags.size() + '|' + String.join(flags, ','));
}
System.debug('OBS ' + String.join(out, ';'));
