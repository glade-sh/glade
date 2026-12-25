@IsTest
private class HolSetIdAsTextWrongT {
    @IsTest static void run() { String came; try { came = HolSetIdAsTextWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetIdAsTextWrong: ' + came); }
}
