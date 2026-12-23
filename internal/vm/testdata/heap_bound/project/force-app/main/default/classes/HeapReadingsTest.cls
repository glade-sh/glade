@IsTest
private class HeapReadingsTest {
    // Each loop reads the heap on every pass and reports the sum of all readings.
    private static final Integer PASSES = 200;

    private static List<Account> records() {
        List<Account> made = new List<Account>();
        for (Integer i = 0; i < PASSES; i++) { made.add(new Account(Name = 'z' + i)); }
        return made;
    }

    private static Integer reading() { return Limits.getHeapSize(); }

    @IsTest static void updateEachRecord() {
        List<Account> kept = records();
        Integer total = 0;
        for (Account a : kept) { a.Phone = '1' + total; total += Limits.getHeapSize(); }
        System.assert(false, 'readings ' + total);
    }
    @IsTest static void readEachRecord() {
        List<Account> kept = records();
        List<String> names = new List<String>();
        Integer total = 0;
        for (Account a : kept) { names.add(a.Name); total += Limits.getHeapSize(); }
        System.assert(false, 'readings ' + total);
    }
    @IsTest static void mapBesideRecords() {
        List<Account> kept = records();
        Map<String, Integer> counts = new Map<String, Integer>();
        Integer total = 0;
        for (Integer i = 0; i < kept.size(); i++) { counts.put('k' + i, i); total += Limits.getHeapSize(); }
        System.assert(false, 'readings ' + total);
    }
    @IsTest static void growRecords() {
        List<Account> kept = new List<Account>();
        Integer total = 0;
        for (Integer i = 0; i < PASSES; i++) { kept.add(new Account(Name = 'z' + i)); total += Limits.getHeapSize(); }
        System.assert(false, 'readings ' + total);
    }
    @IsTest static void readInHelper() {
        List<Account> kept = records();
        Integer total = 0;
        for (Account a : kept) { a.Phone = '2'; total += reading(); }
        System.assert(false, 'readings ' + total);
    }
}
