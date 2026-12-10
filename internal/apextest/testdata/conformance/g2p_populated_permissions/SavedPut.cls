public class SavedPut {
    public static String observe() {
        ObjectPermissions row = new ObjectPermissions(SObjectType='Account', PermissionsRead=true);
        List<String> values = new List<String>();
        for (String field : new List<String>{'PermissionsViewAllFields','PermissionsRead','UnknownProbe'}) {
            try {
                Object old = row.put(field, true);
                values.add(field + '=' + old + '/' + row.get(field));
            } catch (Exception e) { values.add(e.getTypeName() + '|' + e.getMessage()); }
        }
        return String.join(values, ',');
    }
}
