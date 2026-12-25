@IsTest
private class PlfMapGlobalClearT {
    @IsTest static void run() { String came; try { came = PlfMapGlobalClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapGlobalClear: ' + came); }
}
