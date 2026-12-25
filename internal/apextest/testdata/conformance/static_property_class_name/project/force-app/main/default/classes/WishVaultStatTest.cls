@IsTest
private class WishVaultStatTest {
    private static String runAnswer() {
        return WishVaultStat.run();
    }
    @IsTest static void run() {
        String got;
        try { got = runAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
