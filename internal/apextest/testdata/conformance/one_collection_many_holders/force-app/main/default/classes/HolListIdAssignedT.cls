@IsTest
private class HolListIdAssignedT {
    @IsTest static void run() { String came; try { came = HolListIdAssigned.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListIdAssigned: ' + came); }
}
