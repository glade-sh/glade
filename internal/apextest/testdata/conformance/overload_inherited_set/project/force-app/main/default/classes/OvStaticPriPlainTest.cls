@IsTest
private class OvStaticPriPlainTest {
    private static String plainAnswer() {
        return OvStaticPriSub.plain();
    }
    @IsTest static void plain() {
        String got;
        try { got = plainAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
