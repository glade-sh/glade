@IsTest
private class PlfKeySetClearT {
    @IsTest static void run() { String came; try { came = PlfKeySetClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfKeySetClear: ' + came); }
}
