@IsTest
private class WishLexHeldTest {
    private static String partAnswer() {
        return new WishLexHeld.Part().told();
    }
    @IsTest static void part() {
        String got;
        try { got = partAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subPartAnswer() {
        return new WishLexHeld.SubPart().told();
    }
    @IsTest static void subPart() {
        String got;
        try { got = subPartAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String bothAnswer() {
        WishLexHeld.Part p = new WishLexHeld.SubPart();
        return 'part=' + new WishLexHeld.Part().told() + ';sub=' + p.told() + ';part=' + new WishLexHeld.Part().told();
    }
    @IsTest static void both() {
        String got;
        try { got = bothAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
