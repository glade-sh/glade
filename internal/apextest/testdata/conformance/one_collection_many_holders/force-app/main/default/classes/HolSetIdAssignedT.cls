@IsTest
private class HolSetIdAssignedT {
    @IsTest static void run() { String came; try { came = HolSetIdAssigned.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetIdAssigned: ' + came); }
}
