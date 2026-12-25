@IsTest
private class WishViewNullTest {
    private static String coalesceAnswer() {
        return 'yes=' + WishViewNull.coalesce(true) + ';no=' + WishViewNull.coalesce(false);
    }
    @IsTest static void coalesce() {
        String got;
        try { got = coalesceAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String exchangedAnswer() {
        return 'yes=' + WishViewNull.exchanged(true) + ';no=' + WishViewNull.exchanged(false);
    }
    @IsTest static void exchanged() {
        String got;
        try { got = exchangedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
