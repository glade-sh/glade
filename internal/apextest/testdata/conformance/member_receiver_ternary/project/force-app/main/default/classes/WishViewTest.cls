@IsTest
private class WishViewTest {
    private static String ternaryAnswer() {
        return 'yes=' + WishView.ternary(true) + ';no=' + WishView.ternary(false);
    }
    @IsTest static void ternary() {
        String got;
        try { got = ternaryAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String exchangedAnswer() {
        return 'yes=' + WishView.exchanged(true) + ';no=' + WishView.exchanged(false);
    }
    @IsTest static void exchanged() {
        String got;
        try { got = exchangedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
