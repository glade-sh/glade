@IsTest
private class HolListTextAssignedT {
    @IsTest static void run() { String came; try { came = HolListTextAssigned.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListTextAssigned: ' + came); }
}
