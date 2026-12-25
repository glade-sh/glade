@IsTest
private class WishVaultTest {
    private static String loopAnswer() {
        return WishVault.run();
    }
    @IsTest static void loop() {
        String got;
        try { got = loopAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
