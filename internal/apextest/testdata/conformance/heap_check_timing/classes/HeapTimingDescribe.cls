public class HeapTimingDescribe {
    public static Map<String, Schema.DescribeSObjectResult> first =
        new Map<String, Schema.DescribeSObjectResult>();
    public static Map<String, Schema.DescribeSObjectResult> second =
        new Map<String, Schema.DescribeSObjectResult>();
    static {
        Map<String, Schema.SObjectType> available = Schema.getGlobalDescribe();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|objects=' + available.size());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|afterGlobal=' + Limits.getHeapSize());
        List<String> names = new List<String>(available.keySet());
        names.sort();
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            String name = names[Math.mod(i, names.size())];
            String key = i + ':' + name;
            Schema.DescribeSObjectResult description = available.get(name).getDescribe();
            first.put(key, description);
            second.put(key, description);
            if (i == 0 || i == 999 || i == HeapTimingProbe.items - 1) {
                System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|mapHeap=' + Limits.getHeapSize());
            }
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|entries=' + first.size());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|afterMaps=' + Limits.getHeapSize());
        if (HeapTimingProbe.growth != 0) {
            List<String> ballast = new List<String>();
            String chunk = 'z'.repeat(500000);
            for (Integer i = 0; i < HeapTimingProbe.growth; i++) {
                Integer prior = Limits.getHeapSize();
                if (prior >= 51000000) {
                    System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|beforeBallast=' + prior);
                }
                ballast.add(chunk + i);
            }
        }
    }
}
