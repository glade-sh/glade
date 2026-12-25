@IsTest
private class OvPriPlainTest {
    private static String plainAnswer() {
        return new OvPriPlain().plain();
    }
    @IsTest static void plain() {
        String got;
        try { got = plainAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
