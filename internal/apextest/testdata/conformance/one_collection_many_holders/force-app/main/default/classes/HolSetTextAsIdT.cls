@IsTest
private class HolSetTextAsIdT {
    @IsTest static void run() { String came; try { came = HolSetTextAsId.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetTextAsId: ' + came); }
}
