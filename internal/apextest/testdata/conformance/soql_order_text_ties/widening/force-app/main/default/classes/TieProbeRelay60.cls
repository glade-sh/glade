public class TieProbeRelay60 {
    public static String go(Set<Id> ids) {
        return 'asc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name])
            + ' desc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC])
            + ' l5=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name LIMIT 5]);
    }
}
