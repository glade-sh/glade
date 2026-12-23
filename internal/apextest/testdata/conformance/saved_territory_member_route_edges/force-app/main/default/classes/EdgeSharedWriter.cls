public with sharing class EdgeSharedWriter {
    public static String direct(List<SObject> rows) {
        try { insert rows; return 'SUCCESS'; }
        catch (DmlException failure) { return EdgeWriter.format(failure); }
    }
}
