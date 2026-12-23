public class PswUtil {
    public static Boolean armed = false;
    public static String trig;
    public static String err(Database.Error e) {
        return String.valueOf(e.getStatusCode()) + ':' + String.join(e.getFields(), ',') + ':' + e.getMessage().left(40);
    }
    public static String rows(List<Database.SaveResult> rs) {
        List<String> out = new List<String>();
        for (Database.SaveResult r : rs) out.add(r.isSuccess() ? 'ok' : err(r.getErrors()[0]));
        return String.join(out, ';');
    }
    public static String urows(List<Database.UpsertResult> rs) {
        List<String> out = new List<String>();
        for (Database.UpsertResult r : rs) out.add(r.isSuccess() ? 'ok' : err(r.getErrors()[0]));
        return String.join(out, ';');
    }
    public static String thrown(List<SObject> rs) {
        try { insert rs; return 'ok'; } catch (DmlException e) {
            return e.getNumDml() + ':' + e.getDmlType(0) + ':' + String.join(e.getDmlFieldNames(0), ',');
        }
    }
    public static SObject loadedGroup(String tag) {
        SObject g = PermissionSetGroup.SObjectType.newSObject(null, true);
        g.put('DeveloperName', 'PswGroup' + tag);
        g.put('MasterLabel', 'PswGroup' + tag);
        return g;
    }
    public static String loadedValues() {
        Map<String, Object> a = PermissionSetAssignment.SObjectType.newSObject(null, true).getPopulatedFieldsAsMap();
        Map<String, Object> g = PermissionSetGroup.SObjectType.newSObject(null, true).getPopulatedFieldsAsMap();
        List<String> out = new List<String>();
        for (String f : new List<String>{'IsRevoked', 'IsActive'}) out.add('psa.' + f + '=' + (a.containsKey(f) ? String.valueOf(a.get(f)) : '-'));
        for (String f : new List<String>{'HasActivationRequired', 'Language', 'Status'}) out.add('psg.' + f + '=' + (g.containsKey(f) ? String.valueOf(g.get(f)) : '-'));
        return String.join(out, ',');
    }
}
