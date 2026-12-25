@IsTest
private class HolAsObjectsT {
    @IsTest static void run() { String came; try { came = HolAsObjects.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolAsObjects: ' + came); }
}
