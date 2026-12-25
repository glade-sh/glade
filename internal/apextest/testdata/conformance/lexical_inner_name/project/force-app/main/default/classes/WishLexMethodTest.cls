@IsTest
private class WishLexMethodTest {
    private static String partAnswer() {
        return new WishLexMethod.Part().told();
    }
    @IsTest static void part() {
        String got;
        try { got = partAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subPartAnswer() {
        return new WishLexMethod.SubPart().told();
    }
    @IsTest static void subPart() {
        String got;
        try { got = subPartAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String bothAnswer() {
        WishLexMethod.Part p = new WishLexMethod.SubPart();
        return 'part=' + new WishLexMethod.Part().told() + ';sub=' + p.told() + ';part=' + new WishLexMethod.Part().told();
    }
    @IsTest static void both() {
        String got;
        try { got = bothAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
