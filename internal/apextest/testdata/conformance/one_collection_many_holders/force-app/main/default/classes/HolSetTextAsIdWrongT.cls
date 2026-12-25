@IsTest
private class HolSetTextAsIdWrongT {
    @IsTest static void run() { String came; try { came = HolSetTextAsIdWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetTextAsIdWrong: ' + came); }
}
