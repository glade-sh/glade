@IsTest
private class HolListTextAsIdT {
    @IsTest static void run() { String came; try { came = HolListTextAsId.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListTextAsId: ' + came); }
}
