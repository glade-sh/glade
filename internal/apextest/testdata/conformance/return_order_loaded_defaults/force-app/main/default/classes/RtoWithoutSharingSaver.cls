public without sharing class RtoWithoutSharingSaver {
    public static String save(List<SObject> rows) {
        try { insert rows; return 'OK ' + rows.size(); }
        catch (DmlException error) { return error.getDmlType(0) + '|' + error.getDmlMessage(0) + '|' + String.join(error.getDmlFieldNames(0), ','); }
    }
}
