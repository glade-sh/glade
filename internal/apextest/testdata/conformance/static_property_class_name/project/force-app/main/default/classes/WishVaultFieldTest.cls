@IsTest
private class WishVaultFieldTest {
    private static String loopAnswer() {
        return WishVaultField.run();
    }
    @IsTest static void loop() {
        String got;
        try { got = loopAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
