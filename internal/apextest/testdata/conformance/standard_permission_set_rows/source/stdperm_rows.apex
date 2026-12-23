Map<Id, String> licenses = new Map<Id, String>();
for (PermissionSetLicense l : [SELECT Id, DeveloperName FROM PermissionSetLicense]) licenses.put(l.Id, 'PSL:' + l.DeveloperName);
for (UserLicense l : [SELECT Id, LicenseDefinitionKey FROM UserLicense]) licenses.put(l.Id, 'UL:' + l.LicenseDefinitionKey);
Set<String> scope = new Set<String>{'Account', 'Contact'};
List<String> out = new List<String>();
Integer total = 0;
for (ObjectPermissions r : [SELECT ParentId, SobjectType, Parent.Name, Parent.IsOwnedByProfile, Parent.Profile.Name,
        PermissionsRead, PermissionsCreate, PermissionsEdit, PermissionsDelete, PermissionsViewAllRecords, PermissionsModifyAllRecords
        FROM ObjectPermissions WHERE SobjectType IN :scope]) {
    String key;
    if (r.Parent == null) {
        String p = String.valueOf(r.ParentId);
        key = 'N:' + p.substring(0, 3) + ':' + (licenses.containsKey(r.ParentId) ? licenses.get(r.ParentId) : '?');
    } else {
        key = r.Parent.IsOwnedByProfile ? 'P:' + r.Parent.Profile.Name : 'S:' + r.Parent.Name;
    }
    String f = (r.PermissionsRead ? '1' : '0') + (r.PermissionsCreate ? '1' : '0') + (r.PermissionsEdit ? '1' : '0') +
        (r.PermissionsDelete ? '1' : '0') + (r.PermissionsViewAllRecords ? '1' : '0') + (r.PermissionsModifyAllRecords ? '1' : '0');
    out.add('OP|' + key + '|' + r.SobjectType + '|' + f);
    total++;
}
out.sort();
for (String s : out) System.debug('OBS ' + s);
System.debug('OBS OPTOTAL|' + total);
Map<String, List<String>> grouped = new Map<String, List<String>>();
Integer ftotal = 0;
for (FieldPermissions r : [SELECT ParentId, SobjectType, Field, Parent.Name, Parent.IsOwnedByProfile, Parent.Profile.Name,
        PermissionsRead, PermissionsEdit FROM FieldPermissions WHERE SobjectType IN :scope]) {
    String key;
    if (r.Parent == null) {
        String p = String.valueOf(r.ParentId);
        key = 'N:' + p.substring(0, 3) + ':' + (licenses.containsKey(r.ParentId) ? licenses.get(r.ParentId) : '?');
    } else {
        key = r.Parent.IsOwnedByProfile ? 'P:' + r.Parent.Profile.Name : 'S:' + r.Parent.Name;
    }
    key = key + '|' + r.SobjectType + '|' + String.valueOf(r.ParentId).substring(0, 3);
    if (!grouped.containsKey(key)) grouped.put(key, new List<String>());
    grouped.get(key).add(r.Field.substringAfter('.') + ':' + (r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
    ftotal++;
}
List<String> keys = new List<String>(grouped.keySet());
keys.sort();
for (String k : keys) {
    List<String> fs = grouped.get(k);
    fs.sort();
    System.debug('OBS FP|' + k + '|' + fs.size() + '|' + String.join(fs, ','));
}
System.debug('OBS FPTOTAL|' + ftotal);
