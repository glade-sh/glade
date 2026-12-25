@IsTest
private class HolCastObjectsT {
    @IsTest static void run() { String came; try { came = HolCastObjects.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolCastObjects: ' + came); }
}
