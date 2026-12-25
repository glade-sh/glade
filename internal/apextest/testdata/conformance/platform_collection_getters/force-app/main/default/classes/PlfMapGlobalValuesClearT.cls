@IsTest
private class PlfMapGlobalValuesClearT {
    @IsTest static void run() { String came; try { came = PlfMapGlobalValuesClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapGlobalValuesClear: ' + came); }
}
