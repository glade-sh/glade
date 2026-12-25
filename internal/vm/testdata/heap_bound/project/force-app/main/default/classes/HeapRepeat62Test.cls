@IsTest
private class HeapRepeat62Test {
    // The first statement of the handler adds 9 MB to the heap and makes two
    // texts of 22.5 MB. Only the figure from before the exception says that this
    // fits; a walk in the middle of the statement counts the 9 MB too.
    private static Integer nothing = 0;
    private static void fail() { Integer seen = 1 / nothing; }
    private static Integer build(Boolean inACall) {
        Integer seen = 0;
        List<String> gone = new List<String>{ 'g'.repeat(9000000) };
        gone.clear();
        Map<String, String> kept = new Map<String, String>();
        try {
            if (inACall) { fail(); }
            seen = 1 / nothing;
        } catch (MathException e) {
            seen = ((kept.put('a', 'q'.repeat(9000000)) == null ? 1 : 0) + '\u4e2d'.repeat(7500000).repeat(1)).length();
        }
        return seen;
    }
    @IsTest static void inTheBlock() { System.assertEquals(7500001, build(false)); }
    @IsTest static void inACall() { System.assertEquals(7500001, build(true)); }
}
