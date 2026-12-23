public without sharing class TieProbeReader {
    public static String both(Set<Id> ids) {
        return 'asc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name])
            + ' desc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC]);
    }
}
