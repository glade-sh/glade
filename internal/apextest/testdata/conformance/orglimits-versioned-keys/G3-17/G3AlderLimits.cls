public class G3AlderLimits {
    @future
    public static void capture(Id seedId) {
        Map<String, System.OrgLimit> limitsByName = OrgLimits.getMap();
        String observed = 'functions=' + limitsByName.containsKey('DailyFunctionsApiCallLimit')
            + ',asyncTests=' + limitsByName.containsKey('DailyAsyncApexTests')
            + ',parallelTriggers=' + limitsByName.containsKey('PlatformEventTriggersWithParallelProcessing');
        update new Account(Id=seedId, Description=observed);
    }
}
