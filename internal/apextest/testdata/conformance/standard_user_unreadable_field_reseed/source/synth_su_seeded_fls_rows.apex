List<String> fields = new List<String>{'Account.Phone', 'Case.Subject', 'Lead.Title'};
List<String> out = new List<String>();
for (String f : fields) {
    List<FieldPermissions> rows = [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
        WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'Standard User' AND Field = :f];
    List<String> flags = new List<String>();
    for (FieldPermissions r : rows) flags.add((r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
    flags.sort();
    out.add(f + '|' + rows.size() + '|' + String.join(flags, ','));
}
System.debug('OBS ' + String.join(out, ';'));
