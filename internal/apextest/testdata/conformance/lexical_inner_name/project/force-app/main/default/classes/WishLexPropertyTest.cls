@IsTest
private class WishLexPropertyTest {
    private static String partAnswer() {
        return new WishLexProperty.Part().told();
    }
    @IsTest static void part() {
        String got;
        try { got = partAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subPartAnswer() {
        return new WishLexProperty.SubPart().told();
    }
    @IsTest static void subPart() {
        String got;
        try { got = subPartAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String bothAnswer() {
        WishLexProperty.Part p = new WishLexProperty.SubPart();
        return 'part=' + new WishLexProperty.Part().told() + ';sub=' + p.told() + ';part=' + new WishLexProperty.Part().told();
    }
    @IsTest static void both() {
        String got;
        try { got = bothAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
