public class RtwRelay implements Callable {
    public Object call(String action, Map<String, Object> args) {
        if (action == 'load') {
            SObject row = Schema.getGlobalDescribe().get('ReturnOrder').newSObject(null, true);
            row.put('AccountId', (Id) args.get('accountId'));
            return row;
        }
        List<SObject> rows = (List<SObject>) args.get('rows');
        try { insert rows; return 'OK ' + rows.size(); }
        catch (DmlException error) { return error.getDmlType(0) + '|' + String.join(error.getDmlFieldNames(0), ','); }
    }
}
