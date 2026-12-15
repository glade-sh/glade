public class HeapTimingProbe {
    public static String caseId;
    public static Integer items;
    public static Integer growth;
    public static List<String> retained;

    public static void configure(String id, Integer count, Integer size) {
        caseId = id;
        items = count;
        growth = size;
        System.debug(LoggingLevel.ERROR, 'HT|' + caseId + '|limit=' + Limits.getLimitHeapSize());
    }

    public HeapTimingProbe() {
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
    }

    public static void immediate() {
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
    }

    public static void sampled() {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        values.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|cleared=' + Limits.getHeapSize());
        System.assertEquals(0, values.size());
    }

    public static void loopImmediate() {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        for (Integer i = 0; i < 2; i++) {
            values.add('y'.repeat(HeapTimingProbe.growth));
            values.clear();
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|cleared=' + Limits.getHeapSize());
    }

    public static void loopEdge() {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        for (Integer i = 0; i < 2; i++) {
            if (i == 0) {
                values.add('y'.repeat(HeapTimingProbe.growth));
                System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
            } else {
                System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|nextIteration=' + Limits.getHeapSize());
                values.clear();
            }
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|cleared=' + Limits.getHeapSize());
    }

    public static void queryWithHeap() {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        Integer result = [SELECT COUNT() FROM Account WHERE Name = 'Heap Timing Fixture'];
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|afterQuery=' + Limits.getHeapSize());
        values.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|cleared=' + Limits.getHeapSize());
        System.assertEquals(0, values.size());
    }

    public static void dmlWithHeap() {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        Account record = new Account(Name = 'Heap Timing Fixture');
        insert record;
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|afterInsert=' + Limits.getHeapSize());
        values.clear();
        delete record;
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|cleared=' + Limits.getHeapSize());
    }

    public static List<String> returnHeap() {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        return values;
    }

    public static List<String> returnAfterClear() {
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        values.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|cleared=' + Limits.getHeapSize());
        System.assertEquals(0, values.size());
        return values;
    }
}
