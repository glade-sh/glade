@IsTest
private class WishLexStaticPrivateTest {
    private static String partAnswer() {
        return new WishLexStaticPrivate.Part().told();
    }
    @IsTest static void part() {
        String got;
        try { got = partAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subPartAnswer() {
        return new WishLexStaticPrivate.SubPart().told();
    }
    @IsTest static void subPart() {
        String got;
        try { got = subPartAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String bothAnswer() {
        WishLexStaticPrivate.Part p = new WishLexStaticPrivate.SubPart();
        return 'part=' + new WishLexStaticPrivate.Part().told() + ';sub=' + p.told() + ';part=' + new WishLexStaticPrivate.Part().told();
    }
    @IsTest static void both() {
        String got;
        try { got = bothAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
