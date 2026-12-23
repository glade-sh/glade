List<String> flags = new List<String>();
for (FieldPermissions r : [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
        WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'Standard User' AND Field = 'Case.AccountId']) {
    flags.add((r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
}
flags.sort();
System.debug('OBS Case.AccountId|' + flags.size() + '|' + String.join(flags, ','));
