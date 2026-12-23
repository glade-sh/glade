public class RtwCatalogRelay implements Callable {
    public Object call(String action, Map<String, Object> args) {
        if (action == 'load') {
            Schema.SObjectType token = Schema.getGlobalDescribe().get((String) args.get('type'));
            if (token == null) return 'absent';
            SObject row = token.newSObject(null, true);
            Map<String, Object> fields = (Map<String, Object>) args.get('fields');
            for (String name : fields.keySet()) row.put(name, fields.get(name));
            return row;
        }
        List<SObject> rows = (List<SObject>) args.get('rows');
        try { insert rows; return 'OK ' + rows.size(); }
        catch (DmlException error) { return error.getDmlType(0) + '|' + String.join(error.getDmlFieldNames(0), ','); }
    }
}
