@IsTest
private class WishVaultUserTest {
    private static String outsideAnswer() {
        return WishVaultUser.outside();
    }
    @IsTest static void outside() {
        String got;
        try { got = outsideAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String writtenAnswer() {
        return WishVaultUser.written();
    }
    @IsTest static void written() {
        String got;
        try { got = writtenAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String localAnswer() {
        return WishVaultUser.local();
    }
    @IsTest static void local() {
        String got;
        try { got = localAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String fieldAnswer() {
        return new WishVaultUser().field();
    }
    @IsTest static void field() {
        String got;
        try { got = fieldAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
