Id pid = UserInfo.getProfileId();
List<String> rows = new List<String>();
for (String objectName : new List<String>{'Profile', 'PermissionSet'}) {
    String keyField = objectName == 'Profile' ? 'Id' : 'ProfileId';
    String permission = 'PermissionsAccessSubscriber';
    for (String projection : new List<String>{
        permission, 'Name, ' + permission, 'FIELDS(STANDARD)', 'FIELDS(STANDARD), ' + permission
    }) {
        try {
            List<SObject> records = Database.query('SELECT ' + projection + ' FROM ' + objectName + ' WHERE ' + keyField + ' = :pid LIMIT 1');
            rows.add(String.valueOf(records[0].get(permission)));
        } catch (QueryException e) {
            rows.add('QueryException');
        } catch (SObjectException e) {
            rows.add('SObjectException');
        }
    }
}
System.assert(false, 'GLADE_PROJECTION|' + String.join(rows, '|'));
