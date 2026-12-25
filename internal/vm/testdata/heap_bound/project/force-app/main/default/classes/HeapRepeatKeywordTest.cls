@IsTest
private class HeapRepeatKeywordTest {
    // The statement of HeapRepeat67Test in a method declared with testMethod.
    private static Integer nothing = 0;
    static testMethod void outer() { inner(); }
    static testMethod void inner() {
        Integer seen = 0;
        List<String> gone = new List<String>{ 'g'.leftPad(4500000), 'h'.leftPad(4500000) };
        gone.clear();
        Map<String, String> kept = new Map<String, String>();
        try {
            seen = 1 / nothing;
        } catch (MathException e) {
            seen = ((kept.put('a', 'q'.leftPad(9000000)) == null ? 1 : 0) + '\u4e2d'.repeat(7500000).repeat(1)).length();
        }
        System.assertEquals(7500001, seen);
    }
}
