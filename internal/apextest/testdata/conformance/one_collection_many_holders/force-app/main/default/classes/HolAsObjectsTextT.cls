@IsTest
private class HolAsObjectsTextT {
    @IsTest static void run() { String came; try { came = HolAsObjectsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolAsObjectsText: ' + came); }
}
