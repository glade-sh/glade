@IsTest
private class HolSetObjectsT {
    @IsTest static void run() { String came; try { came = HolSetObjects.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetObjects: ' + came); }
}
