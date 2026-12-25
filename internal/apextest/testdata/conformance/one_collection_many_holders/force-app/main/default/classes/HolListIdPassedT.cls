@IsTest
private class HolListIdPassedT {
    @IsTest static void run() { String came; try { came = HolListIdPassed.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListIdPassed: ' + came); }
}
