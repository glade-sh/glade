public with sharing class StdSharedWriter {
    public static String attempt(List<SObject> rows) { return StdWriter.attempt(rows); }
    public static String direct(List<SObject> rows) {
        String observed = '';
        try {
            insert rows;
            observed = 'SUCCESS';
        } catch (DmlException failure) {
            for (Integer i = 0; i < failure.getNumDml(); i++) {
                observed += failure.getDmlIndex(i) + '=' + String.valueOf(failure.getDmlType(i)) + '/' + String.join(failure.getDmlFieldNames(i), ',') + ';';
            }
        } catch (Exception other) {
            observed = other.getTypeName() + '/' + String.valueOf(other.getMessage()).replace(' ', '_');
        }
        return observed;
    }
}
