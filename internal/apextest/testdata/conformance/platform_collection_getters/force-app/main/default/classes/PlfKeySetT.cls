@IsTest
private class PlfKeySetT {
    @IsTest static void run() { String came; try { came = PlfKeySet.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfKeySet: ' + came); }
}
