@IsTest
private class WishVaultQualTest {
    private static String loopAnswer() {
        return WishVaultQual.run();
    }
    @IsTest static void loop() {
        String got;
        try { got = loopAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
