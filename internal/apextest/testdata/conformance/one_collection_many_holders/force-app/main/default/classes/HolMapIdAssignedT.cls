@IsTest
private class HolMapIdAssignedT {
    @IsTest static void run() { String came; try { came = HolMapIdAssigned.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolMapIdAssigned: ' + came); }
}
