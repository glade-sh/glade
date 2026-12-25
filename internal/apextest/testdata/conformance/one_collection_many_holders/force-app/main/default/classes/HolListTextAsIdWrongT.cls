@IsTest
private class HolListTextAsIdWrongT {
    @IsTest static void run() { String came; try { came = HolListTextAsIdWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListTextAsIdWrong: ' + came); }
}
