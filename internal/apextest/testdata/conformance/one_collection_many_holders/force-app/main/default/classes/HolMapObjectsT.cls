@IsTest
private class HolMapObjectsT {
    @IsTest static void run() { String came; try { came = HolMapObjects.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolMapObjects: ' + came); }
}
