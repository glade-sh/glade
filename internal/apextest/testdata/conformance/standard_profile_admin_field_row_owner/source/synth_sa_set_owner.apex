List<PermissionSet> sets = [SELECT Id FROM PermissionSet WHERE IsOwnedByProfile = true AND Profile.Name = 'System Administrator' ORDER BY Id];
Map<Id, Integer> idx = new Map<Id, Integer>();
for (PermissionSet s : sets) idx.put(s.Id, idx.size());
List<String> out = new List<String>{'SASETS|' + sets.size()};
for (String f : new List<String>{'Contact.Title', 'Contact.Fax', 'Contact.Department', 'Product2.Family'}) {
    List<String> cells = new List<String>();
    for (FieldPermissions r : [SELECT ParentId, PermissionsRead, PermissionsEdit FROM FieldPermissions
            WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'System Administrator' AND Field = :f]) {
        cells.add('S' + idx.get(r.ParentId) + ':' + (r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
    }
    cells.sort();
    out.add('SA.' + f + '|' + cells.size() + '|' + String.join(cells, ','));
}
System.debug('OBS ' + String.join(out, ';'));
