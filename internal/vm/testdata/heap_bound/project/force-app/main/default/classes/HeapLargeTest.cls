// Heaps above the 10,000,000 bytes Limits.getLimitHeapSize() reports and below
// the 50 MiB where Salesforce throws.
@IsTest
private class HeapLargeTest {
    private static List<String> held(Integer count) {
        String chunk = 'x'.repeat(100000);
        List<String> rows = new List<String>();
        for (Integer i = 0; i < count; i++) { rows.add(chunk + i); }
        return rows;
    }
    @IsTest static void scalarsBesideIt() {
        List<String> rows = held(120);
        Integer total = 0;
        for (Integer i = 0; i < 1000; i++) { total += Math.mod(i, 7); }
        System.assertEquals(120, rows.size());
    }
    @IsTest static void objectsBesideIt() {
        List<String> rows = held(120);
        for (Integer i = 0; i < 500; i++) {
            HeapHolder holder = new HeapHolder('h' + i);
            holder.push(rows[Math.mod(i, 120)].substring(0, 10));
            HeapHolder.registry.put(i, holder);
        }
        System.assertEquals(500, HeapHolder.registry.size());
    }
    @IsTest static void clearedAndFilledAgain() {
        for (Integer round = 0; round < 6; round++) {
            List<String> rows = held(200);
            rows.clear();
        }
    }
}
