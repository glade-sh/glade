@IsTest private class H060ESample67 {
    private static void exercise(Integer payload, Boolean initialize) {
        Integer entry = Limits.getHeapSize();
        List<String> held = new List<String>();
        Integer whole = payload / 100000;
        String base = 'h'.repeat(100000);
        for (Integer i = 0; i < whole; i++) {
            held.add(base + String.valueOf(i));
        }
        String tail = 't'.repeat(Math.mod(payload, 100000));
        Integer beforeRead = Limits.getHeapSize();
        if (initialize && H060COne67.marker != null) {
            System.assert(false, 'Non-null marker');
        }
        Integer afterRead = Limits.getHeapSize();
        System.assert(false, 'H060S|' + entry + '|' + beforeRead + '|' + afterRead);
    }
    @IsTest static void n00() { exercise(0, false); }
    @IsTest static void c00() { exercise(0, true); }
    @IsTest static void n01() { exercise(100000, false); }
    @IsTest static void c01() { exercise(100000, true); }
}
