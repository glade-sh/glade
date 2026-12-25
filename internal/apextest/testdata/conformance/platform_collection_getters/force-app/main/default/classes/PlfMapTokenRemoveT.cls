@IsTest
private class PlfMapTokenRemoveT {
    @IsTest static void run() { String came; try { came = PlfMapTokenRemove.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapTokenRemove: ' + came); }
}
