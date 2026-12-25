@IsTest
private class HolSetTextAssignedT {
    @IsTest static void run() { String came; try { came = HolSetTextAssigned.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetTextAssigned: ' + came); }
}
