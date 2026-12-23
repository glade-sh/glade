Map<String, String> wanted = new Map<String, String>{'Contract Manager' => 'Account.Phone', 'Marketing User' => 'Contact.Title', 'Standard User' => 'Account.Fax'};
List<String> out = new List<String>();
for (String p : wanted.keySet()) {
    List<FieldPermissions> rows = [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
        WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = :p AND Field = :wanted.get(p)];
    String cell = p + '|' + wanted.get(p) + '|' + rows.size();
    for (FieldPermissions r : rows) cell += '|' + (r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0');
    out.add(cell);
}
out.sort();
System.debug('OBS ' + String.join(out, ';'));
