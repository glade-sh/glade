@IsTest
private class HolSetNoIdAsIdT {
    @IsTest static void run() { String came; try { came = HolSetNoIdAsId.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetNoIdAsId: ' + came); }
}
