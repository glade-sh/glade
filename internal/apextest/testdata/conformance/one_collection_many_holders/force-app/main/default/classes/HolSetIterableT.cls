@IsTest
private class HolSetIterableT {
    @IsTest static void run() { String came; try { came = HolSetIterable.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetIterable: ' + came); }
}
