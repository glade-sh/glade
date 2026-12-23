public class TieProbeAsync {
    public static String both(Set<Id> ids) {
        return 'asc=' + TieProbeKit.labels([SELECT Id, Name FROM Account WHERE Id IN :ids ORDER BY Name], ids)
            + ' desc=' + TieProbeKit.labels([SELECT Id, Name FROM Account WHERE Id IN :ids ORDER BY Name DESC], ids);
    }
    @future public static void viaFuture(Set<Id> ids) {
        TieProbeKit.log('future', both(ids));
    }
}
