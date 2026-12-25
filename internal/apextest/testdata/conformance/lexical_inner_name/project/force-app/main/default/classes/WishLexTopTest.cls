@IsTest
private class WishLexTopTest {
    private static String inheritedAnswer() {
        return new WishLexTop.Low().told();
    }
    @IsTest static void inherited() {
        String got;
        try { got = inheritedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String qualifiedAnswer() {
        return new WishLexTopLow().told() + ',' + new WishLexTopLow().own();
    }
    @IsTest static void qualified() {
        String got;
        try { got = qualifiedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
