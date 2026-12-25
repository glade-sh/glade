@IsTest
private class HolSetIdPassedT {
    @IsTest static void run() { String came; try { came = HolSetIdPassed.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetIdPassed: ' + came); }
}
