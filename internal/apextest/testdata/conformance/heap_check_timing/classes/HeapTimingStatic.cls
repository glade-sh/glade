public class HeapTimingStatic {
    public static Integer remaining;
    static {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        values.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|cleared=' + Limits.getHeapSize());
        System.assertEquals(0, values.size());
        remaining = values.size();
    }
}
