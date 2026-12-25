@IsTest
private class PlfMapGlobalRemoveT {
    @IsTest static void run() { String came; try { came = PlfMapGlobalRemove.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapGlobalRemove: ' + came); }
}
