@IsTest
private class PlfMapGlobalT {
    @IsTest static void run() { String came; try { came = PlfMapGlobal.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapGlobal: ' + came); }
}
