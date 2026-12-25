@IsTest
private class HolListNoIdAsIdT {
    @IsTest static void run() { String came; try { came = HolListNoIdAsId.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListNoIdAsId: ' + came); }
}
