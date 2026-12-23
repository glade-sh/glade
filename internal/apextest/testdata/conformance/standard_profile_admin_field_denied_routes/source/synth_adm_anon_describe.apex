Map<String, Schema.SObjectField> fieldMap = Schema.getGlobalDescribe().get('Contact').getDescribe().fields.getMap();
String dyn = fieldMap.containsKey('Title') ? 'present' : 'absent';
if (fieldMap.containsKey('Title')) {
    Schema.DescribeFieldResult d = fieldMap.get('Title').getDescribe();
    dyn = (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0');
}
Schema.DescribeFieldResult fax = fieldMap.get('Fax').getDescribe();
List<String> flags = new List<String>();
for (FieldPermissions r : [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
        WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'System Administrator' AND Field = 'Contact.Title']) {
    flags.add((r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
}
flags.sort();
System.debug('OBS D=' + dyn + ';F=' + (fax.isAccessible() ? '1' : '0') + (fax.isUpdateable() ? '1' : '0') + (fax.isCreateable() ? '1' : '0')
    + ';ROWS=' + flags.size() + '|' + String.join(flags, ','));
