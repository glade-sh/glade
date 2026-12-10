@IsTest private class HeapSetupStages {
    private static void measure(Integer stage, Integer payload) {
        if (stage == 0) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        Integer entry = Limits.getHeapSize();
        if (stage == 1) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        List<String> held = new List<String>();
        if (stage == 2) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        Integer whole = payload / 100000;
        if (stage == 3) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        String base = 'h'.repeat(100000);
        if (stage == 4) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        for (Integer i = 0; i < whole; i++) {
            held.add(base + String.valueOf(i));
        }
        if (stage == 5) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        Integer remainder = Math.mod(payload, 100000);
        if (stage == 6) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        String tail = 't'.repeat(remainder);
        System.assert(false, 'HEAP|' + Limits.getHeapSize());
    }
    @IsTest static void entry() { measure(0, 0); }
    @IsTest static void adjacent() { measure(1, 0); }
    @IsTest static void listInit() { measure(2, 0); }
    @IsTest static void division() { measure(3, 0); }
    @IsTest static void baseString() { measure(4, 0); }
    @IsTest static void emptyLoop() { measure(5, 0); }
    @IsTest static void filledLoop() { measure(5, 100000); }
    @IsTest static void emptyRemainder() { measure(6, 0); }
    @IsTest static void filledRemainder() { measure(6, 100000); }
    @IsTest static void emptyTail() { measure(7, 0); }
    @IsTest static void filledTail() { measure(7, 100000); }
}
