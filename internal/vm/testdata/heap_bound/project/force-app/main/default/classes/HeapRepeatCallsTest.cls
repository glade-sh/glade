@IsTest
private class HeapRepeatCallsTest {
    // A test method that another one calls, or that calls itself, runs below the
    // entry of the test like a helper of the class. It is the statement of
    // HeapRepeat67Test, and nothing else in this class names that method.
    private static Integer nothing = 0;
    private static Integer calls = 0;
    @IsTest static void outer() { inner(); }
    @IsTest static void inner() {
        Integer seen = 0;
        List<String> gone = new List<String>{ grown(), grown() };
        gone.clear();
        Map<String, String> kept = new Map<String, String>();
        try {
            seen = 1 / nothing;
        } catch (MathException e) {
            seen = ((kept.put('a', 'q'.repeat(9000000)) == null ? 1 : 0) + '\u4e2d'.repeat(7500000).repeat(1)).length();
        }
        System.assertEquals(7500001, seen);
    }
    @IsTest static void again() {
        calls++;
        if (calls == 1) { again(); return; }
        inner();
    }
    private static String grown() { return 'g'.leftPad(4500000); }
}
