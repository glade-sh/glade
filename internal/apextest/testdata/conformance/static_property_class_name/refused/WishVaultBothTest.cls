@IsTest
private class WishVaultBothTest {
    private static String loopAnswer() {
        return WishVaultBoth.run();
    }
    @IsTest static void loop() {
        String got;
        try { got = loopAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
