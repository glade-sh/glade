public without sharing class EdgeWriter {
    public static String direct(List<SObject> rows) {
        try { insert rows; return 'SUCCESS'; }
        catch (DmlException failure) { return format(failure); }
    }
    public static String format(DmlException failure) {
        String observed = '';
        for (Integer i = 0; i < failure.getNumDml(); i++) {
            observed += failure.getDmlIndex(i) + '=' + String.valueOf(failure.getDmlType(i)) + '/' + String.join(failure.getDmlFieldNames(i), ',') + ';';
        }
        return observed;
    }
}
