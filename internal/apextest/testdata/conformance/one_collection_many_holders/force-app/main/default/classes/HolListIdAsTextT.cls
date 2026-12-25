@IsTest
private class HolListIdAsTextT {
    @IsTest static void run() { String came; try { came = HolListIdAsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListIdAsText: ' + came); }
}
