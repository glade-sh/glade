@IsTest
private class PlfMapGlobalPutT {
    @IsTest static void run() { String came; try { came = PlfMapGlobalPut.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapGlobalPut: ' + came); }
}
