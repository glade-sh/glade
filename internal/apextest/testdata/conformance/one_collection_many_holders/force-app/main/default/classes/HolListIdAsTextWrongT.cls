@IsTest
private class HolListIdAsTextWrongT {
    @IsTest static void run() { String came; try { came = HolListIdAsTextWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListIdAsTextWrong: ' + came); }
}
