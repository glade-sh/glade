// Each method passes the 50 MiB where Salesforce throws. The exception cannot
// be caught and its message holds the heap figure.
@IsTest
private class HeapThrowTest {
    private static List<String> held(Integer count) {
        String chunk = 'x'.repeat(100000);
        List<String> rows = new List<String>();
        for (Integer i = 0; i < count; i++) { rows.add(chunk + i); }
        return rows;
    }
    @IsTest static void inTheTestMethod() {
        String chunk = 'x'.repeat(100000);
        List<String> rows = new List<String>();
        for (Integer i = 0; i < 600; i++) { rows.add(chunk + i); }
    }
    @IsTest static void inAHelper() {
        HeapHolder.unit = 100000;
        for (Integer i = 0; i < 600; i++) { HeapHolder.grow(HeapHolder.cache, i); }
    }
    @IsTest static void inATemporaryString() {
        List<String> rows = held(520);
        String big = 'y'.repeat(300000);
        Integer total = 0;
        for (Integer i = 0; i < 20; i++) { total += (big + i).length(); }
    }
    @IsTest static void insideTry() {
        try {
            List<String> rows = held(600);
        } catch (Exception e) {
            System.debug(e.getMessage());
        }
    }
}
