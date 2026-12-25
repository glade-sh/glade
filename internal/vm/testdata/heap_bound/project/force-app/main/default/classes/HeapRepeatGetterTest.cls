@IsTest
private class HeapRepeatGetterTest {
    // The statement of HeapRepeat67Test with its long text from a getter.
    private static Integer nothing = 0;
    private static String wide { get { return '\u4e2d'.repeat(7500000).repeat(1); } }
    private static void build() {
        Integer seen = 0;
        List<String> gone = new List<String>{ 'g'.leftPad(4500000), 'h'.leftPad(4500000) };
        gone.clear();
        Map<String, String> kept = new Map<String, String>();
        try {
            seen = 1 / nothing;
        } catch (MathException e) {
            seen = ((kept.put('a', 'q'.leftPad(9000000)) == null ? 1 : 0) + wide).length();
        }
        System.assertEquals(7500001, seen);
    }
    @IsTest static void throughAHelper() { build(); }
}
