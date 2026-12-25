@IsTest
private class HolMapIdAsTextT {
    @IsTest static void run() { String came; try { came = HolMapIdAsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolMapIdAsText: ' + came); }
}
