@IsTest
private class HolSetIdAsTextT {
    @IsTest static void run() { String came; try { came = HolSetIdAsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetIdAsText: ' + came); }
}
