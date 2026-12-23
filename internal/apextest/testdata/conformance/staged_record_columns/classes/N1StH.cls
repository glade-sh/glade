@IsTest public class N1StH {
    public static List<String> out = new List<String>();
    public static String T = 'ExtlRecShrStagedRecord';
    public static String err(Exception e) {
        String m = e.getTypeName() + ':' + e.getMessage();
        if (e instanceof DmlException && ((DmlException) e).getNumDml() > 0) {
            DmlException d = (DmlException) e;
            m += '|' + d.getDmlType(0) + '|' + d.getDmlFieldNames(0) + '|' + d.getDmlMessage(0);
        }
        return m.replaceAll('[a-zA-Z0-9]{15,18}(?=\\W|$)', '<id>');
    }
    public static SObject row(Id parent, Object payload) {
        SObject r = Schema.getGlobalDescribe().get(T).newSObject(null, true);
        if (parent != null) r.put('ParentRecordId', parent);
        if (payload != null) r.put('Payload', payload);
        return r;
    }
    public static void put(SObject r, String f, Object v) {
        try { r.put(f, v); out.add('put ' + f + '=' + String.valueOf(v) + ' -> ' + String.valueOf(r.get(f))); }
        catch (Exception e) { out.add('put ' + f + '=' + String.valueOf(v) + ' ! ' + err(e)); }
    }
    public static void ins(String label, SObject r) {
        try { insert r; out.add(label + ' inserted'); } catch (Exception e) { out.add(label + ' ! ' + err(e)); }
    }
    public static void q(String label, String soql) {
        try {
            List<String> rows = new List<String>();
            for (SObject r : Database.query(soql)) {
                rows.add(String.valueOf(r.get('Payload')) + '/' + String.valueOf(r.get('SourceName')) + '/name=' + (r.get('Name') == null ? 'null' : (String.valueOf(r.get('Name')) == String.valueOf(r.Id) ? 'id' : 'other' + String.valueOf(r.get('Name')).length())) + '/acct=' + (r.get('AccountId') != null));
            }
            out.add(label + ' ' + String.join(rows, ';'));
        } catch (Exception e) { out.add(label + ' ! ' + err(e)); }
    }
    public static Account parent() { Account a = new Account(Name = 'N1 staged parent'); insert a; return a; }
    public static Boolean absent() { return Schema.getGlobalDescribe().get(T) == null; }
    public static void done() { System.assert(false, 'OBS|' + JSON.serialize(out)); }
}
