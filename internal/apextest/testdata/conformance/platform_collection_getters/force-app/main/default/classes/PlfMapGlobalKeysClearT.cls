@IsTest
private class PlfMapGlobalKeysClearT {
    @IsTest static void run() { String came; try { came = PlfMapGlobalKeysClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapGlobalKeysClear: ' + came); }
}
