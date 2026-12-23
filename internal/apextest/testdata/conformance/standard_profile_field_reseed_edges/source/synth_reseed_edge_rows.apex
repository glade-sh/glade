List<String> fields = new List<String>{'Contact.Fax', 'Contact.HomePhone', 'Contact.Phone', 'Product2.Family', 'Product2.ProductCode'};
List<String> out = new List<String>();
for (String f : fields) {
    List<FieldPermissions> rows = [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
        WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'Standard User' AND Field = :f];
    List<String> flags = new List<String>();
    for (FieldPermissions r : rows) flags.add((r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
    flags.sort();
    out.add('SU.' + f + '|' + rows.size() + '|' + String.join(flags, ','));
}
List<FieldPermissions> adminRows = [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
    WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'System Administrator' AND Field = 'Contact.Title'];
out.add('SA.Contact.Title|' + adminRows.size());
System.debug('OBS ' + String.join(out, ';'));
