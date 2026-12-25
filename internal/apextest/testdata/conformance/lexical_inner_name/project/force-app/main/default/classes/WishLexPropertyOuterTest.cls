@IsTest
private class WishLexPropertyOuterTest {
    private static String partAnswer() {
        return new WishLexPropertyOuter.Part().told();
    }
    @IsTest static void part() {
        String got;
        try { got = partAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subPartAnswer() {
        return new WishLexPropertyOuter.SubPart().told();
    }
    @IsTest static void subPart() {
        String got;
        try { got = subPartAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String bothAnswer() {
        WishLexPropertyOuter.Part p = new WishLexPropertyOuter.SubPart();
        return 'part=' + new WishLexPropertyOuter.Part().told() + ';sub=' + p.told() + ';part=' + new WishLexPropertyOuter.Part().told();
    }
    @IsTest static void both() {
        String got;
        try { got = bothAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
